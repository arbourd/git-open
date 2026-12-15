package open

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/arbourd/git-open/gitw"
)

var defaultProviders = []Provider{
	{
		baseURL:      "https://github.com",
		commitPrefix: "commit",
		pathPrefix:   "tree",
		prPrefix:     "pull",
		issuePrefix:  "issues",

		rawLineFormat:   "L%l-L%l",
		lineFormat:      "#L%d",
		lineFormatRange: "#L%d-L%d",
	},
	{
		baseURL:      "https://gitlab.com",
		commitPrefix: "-/commit",
		pathPrefix:   "-/tree",
		prPrefix:     "-/merge_requests",
		issuePrefix:  "-/issues",

		rawLineFormat:   "L%l-%l",
		lineFormat:      "#L%d",
		lineFormatRange: "#L%d-%d",
	},
	{
		baseURL:      "https://bitbucket.org",
		commitPrefix: "commits",
		pathPrefix:   "src",
		prPrefix:     "pull-requests",
		issuePrefix:  "issues",

		rawLineFormat:   "lines-%l:%l",
		lineFormat:      "#lines-%d",
		lineFormatRange: "#lines-%d:%d",
	},
	{
		baseURL:      "https://codeberg.org",
		commitPrefix: "commit",
		pathPrefix:   "tree",
		prPrefix:     "pulls",
		issuePrefix:  "issues",

		rawLineFormat:   "L%l-L%l",
		lineFormat:      "#L%d",
		lineFormatRange: "#L%d-L%d",
	},
}

func Providers() []Provider {
	return slices.Concat(defaultProviders, fromConfig())
}

// Provider defines the base URL, path prefixes, and line anchors for a Git host.
type Provider struct {
	baseURL      string
	commitPrefix string
	pathPrefix   string
	prPrefix     string
	issuePrefix  string

	rawLineFormat   string
	lineFormat      string
	lineFormatRange string
}

// BaseURL returns the URL prefix shared by repositories on the provider.
func (p Provider) BaseURL() string {
	return p.baseURL
}

// CommitURL returns the URL for commitSHA in repo.
func (p Provider) CommitURL(repo, commitSHA string) string {
	return escapePath(strings.Join([]string{p.baseURL, repo, p.commitPrefix, commitSHA}, "/"))
}

// PullRequestURL returns the URL for pull request n in repo.
func (p Provider) PullRequestURL(repo, n string) (string, error) {
	if p.prPrefix == "" {
		return "", fmt.Errorf("provider %q has no prprefix", p.baseURL)
	}
	return escapePath(strings.Join([]string{p.baseURL, repo, p.prPrefix, n}, "/")), nil
}

// IssueURL returns the URL for issue n in repo.
func (p Provider) IssueURL(repo, n string) (string, error) {
	if p.issuePrefix == "" {
		return "", fmt.Errorf("provider %q has no issueprefix", p.baseURL)
	}
	return escapePath(strings.Join([]string{p.baseURL, repo, p.issuePrefix, n}, "/")), nil
}

// PathURL returns the URL for path at ref, with a line anchor when supported.
// An empty path selects the tree at ref.
func (p Provider) PathURL(repo, ref, path string, lstart, lend int) string {
	u := strings.Join([]string{p.baseURL, repo, p.pathPrefix, ref, path}, "/")
	return escapePath(u) + p.lineAnchor(lstart, lend)
}

// RootURL returns the repository's landing page URL.
func (p Provider) RootURL(repo string) string {
	return escapePath(strings.Join([]string{p.baseURL, repo}, "/"))
}

// lineAnchor formats a URL fragment for a line or range.
// A range falls back to its start line when the provider only supports single lines.
func (p Provider) lineAnchor(start, end int) string {
	if start == 0 || p.lineFormat == "" {
		return ""
	}
	if end == 0 || p.lineFormatRange == "" {
		return fmt.Sprintf(p.lineFormat, start)
	}
	return fmt.Sprintf(p.lineFormatRange, start, end)
}

const getRegex = `^open\..*(prefix|format)$`

// fromConfig loads custom providers from Git config. Each open subsection
// names a base URL and sets the path prefixes and optional line format.
//
//	[open "https://git.mydomain.dev"]
//	  commitprefix = commit
//	  pathprefix = tree
//	  prprefix = pulls
//	  issueprefix = issues
//	  lineformat = L%l-L%l
func fromConfig() []Provider {
	providers := []Provider{}
	out := gitw.ConfigGetRegexp(getRegex)
	if len(out) == 0 {
		return providers
	}

	var order []string
	urls := make(map[string]*Provider)
	for line := range strings.SplitSeq(out, "\n") {
		s := strings.SplitN(line, " ", 2)
		if len(s) != 2 {
			continue
		}
		fullKey, value := s[0], s[1]

		rest, ok := strings.CutPrefix(fullKey, "open.")
		if !ok {
			continue
		}

		i := strings.LastIndex(rest, ".")
		if i == -1 {
			continue
		}

		rawURL, key := rest[:i], rest[i+1:]

		entry := urls[rawURL]
		if entry == nil {
			entry = &Provider{}
			urls[rawURL] = entry
			order = append(order, rawURL)
		}

		switch key {
		case "commitprefix":
			entry.commitPrefix = value
		case "pathprefix":
			entry.pathPrefix = value
		case "prprefix":
			entry.prPrefix = value
		case "issueprefix":
			entry.issuePrefix = value
		case "lineformat":
			entry.rawLineFormat = value
		}
	}

	for _, k := range order {
		var skip bool

		u, err := url.Parse(k)
		if err != nil || !isWebURL(u) {
			fmt.Fprintf(os.Stderr, "warning: invalid provider URL in git config: %q, skipping provider\n", k)
			skip = true
		}

		v := urls[k]
		if v.commitPrefix == "" {
			fmt.Fprintf(os.Stderr, "warning: provider %q is missing commitprefix in git config, skipping provider\n", k)
			skip = true
		}
		if v.pathPrefix == "" {
			fmt.Fprintf(os.Stderr, "warning: provider %q is missing pathprefix in git config, skipping provider\n", k)
			skip = true
		}
		if skip {
			continue
		}

		lineFormat, lineFormatRange, err := parseRawLineFormat(v.rawLineFormat)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: invalid lineformat for %q in git config: %v\n", k, err)
		} else if lineFormat == "" {
			fmt.Fprintf(os.Stderr, "warning: provider %q is missing lineformat in git config\n", k)
		}

		v.baseURL = k
		v.lineFormat = lineFormat
		v.lineFormatRange = lineFormatRange
		providers = append(providers, *v)
	}

	return providers
}

// parseRawLineFormat builds fmt templates for URL fragments from the configured %l verbs.
// One verb defines a single line. Two define a range and its single-line fallback.
func parseRawLineFormat(rawLineFormat string) (lineFormat, lineFormatRange string, err error) {
	count, err := validateLineFormat(rawLineFormat)
	if err != nil {
		return "", "", err
	}
	if count == 0 {
		return "", "", nil
	}
	if !strings.HasPrefix(rawLineFormat, "#") {
		rawLineFormat = "#" + rawLineFormat
	}

	rawLineFormat = ltod(rawLineFormat)
	if strings.Count(rawLineFormat, "%d") != count {
		return "", "", errors.New("ambiguous line format: escaped `%%` collides with `%d`")
	}

	if count == 1 {
		return rawLineFormat, "", nil
	}

	lineFormat = strings.SplitAfterN(rawLineFormat, "%d", 2)[0]
	return lineFormat, rawLineFormat, nil
}

// validateLineFormat counts up to two %l verbs and accepts %% as a literal percent.
func validateLineFormat(format string) (count int, err error) {
	stripped := strings.ReplaceAll(format, "%%", "")
	count = strings.Count(stripped, "%l")
	if strings.Count(stripped, "%") != count {
		return 0, fmt.Errorf("unsupported verb in line format: %q", format)
	}
	if count > 2 {
		return 0, fmt.Errorf("too many %%l verbs in line format (max 2): %q", format)
	}

	return count, nil
}

func ltod(s string) string {
	return strings.ReplaceAll(s, "%l", "%d")
}

// escapePath escapes URL path characters, preserves slash separators, and removes a trailing slash.
func escapePath(u string) string {
	return strings.TrimSuffix(strings.ReplaceAll(url.PathEscape(u), "%2F", "/"), "/")
}
