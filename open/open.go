package open

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/arbourd/git-open/gitw"
)

// Type identifies what a Git URL points to.
type Type int

const (
	// Auto infers the target type from the argument.
	Auto Type = iota

	// Commit points to a specific commit.
	Commit

	// Path points to a file or directory at a ref.
	Path

	// Root points to the repository's landing page.
	Root

	// PullRequest points to a pull request or merge request.
	PullRequest

	// Issue points to an issue.
	Issue
)

// isWebURL reports whether u uses HTTP or HTTPS and has a host name.
func isWebURL(u *url.URL) bool {
	return u.Hostname() != "" && (u.Scheme == "http" || u.Scheme == "https")
}

// InBrowser starts the platform's default URL opener for an HTTP or HTTPS URL.
func InBrowser(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || !isWebURL(u) {
		return errors.New("only http and https URLs with a host can be opened")
	}

	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", "--", rawURL)
	case "windows":
		// rundll32 accepts other protocols, so the scheme check limits it to web URLs.
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL)
	default:
		cmd = exec.Command("xdg-open", "--", rawURL)
	}

	return cmd.Start()
}

// GetURL builds a browser URL for arg in the current repository.
// Auto infers the target type from arg. An empty remote uses Git's default.
// A non-empty ref selects a branch, tag, or commit for a path or tree.
// Commit, pull request, and issue targets require an empty ref.
func GetURL(arg string, t Type, ref, remote string) (string, error) {
	gitroot, err := gitw.Toplevel(".")
	if err != nil {
		// Bare repositories have a Git directory but no working tree.
		gitroot, err = gitw.AbsoluteGitDir(".")
		if err != nil {
			return "", errors.New("not a git repository")
		}
	}

	switch {
	case t == Auto:
		t = parseType(arg)
	case t == Commit && !commitSHARegex.MatchString(arg):
		return "", fmt.Errorf("invalid commit: %q", arg)
	case t == PullRequest && !targetNumberRegex.MatchString(arg):
		return "", fmt.Errorf("invalid pull request number: %q", arg)
	case t == Issue && !targetNumberRegex.MatchString(arg):
		return "", fmt.Errorf("invalid issue number: %q", arg)
	}
	if ref != "" {
		switch t {
		case Commit:
			return "", errors.New("a ref cannot be combined with a commit")
		case PullRequest:
			return "", errors.New("a ref cannot be combined with a pull request")
		case Issue:
			return "", errors.New("a ref cannot be combined with an issue")
		}
		// An empty path selects the tree for the requested ref.
		t = Path
	}
	var lstart, lend int
	if t == Path {
		arg, lstart, lend = parsePath(arg, gitroot)
	}

	remoteURL, err := gitw.RemoteURL(gitroot, remote)
	if err != nil {
		return "", fmt.Errorf("unable to read remote url: %w", err)
	}
	// Without an explicit ref, path URLs use the current branch to select a tree.
	// Other targets work before the first commit because their URLs need no current ref.
	if t == Path && ref == "" {
		if ref, err = gitw.CurrentRef(gitroot); err != nil {
			return "", fmt.Errorf("unable to read current branch: %w", err)
		}
	}

	host, repo, err := parseRepository(remoteURL)
	if err != nil {
		return "", err
	}
	if host == "" {
		return "", errors.New("local remotes are not supported")
	}

	providers := Providers()

	var p Provider
	for _, provider := range providers {
		u, err := url.Parse(provider.BaseURL())
		if err != nil {
			continue
		}
		if u.Host == host {
			p = provider
			break
		}
	}

	if len(p.BaseURL()) == 0 {
		return "", fmt.Errorf("unable to find provider for: \"%s\"", host)
	}

	switch t {
	case Commit:
		return p.CommitURL(repo, arg), nil
	case Path:
		return p.PathURL(repo, ref, arg, lstart, lend), nil
	case Root:
		return p.RootURL(repo), nil
	case PullRequest:
		return p.PullRequestURL(repo, arg)
	case Issue:
		return p.IssueURL(repo, arg)
	}
	return "", fmt.Errorf("unknown target type: %d", t)
}

// parsePath returns a path relative to gitroot and any requested line numbers.
// It preserves missing paths because they may exist at another ref. The root
// and paths outside the repository return an empty path for the ref's tree URL.
func parsePath(path, gitroot string) (rel string, lstart, lend int) {
	if path == "" {
		return "", 0, 0
	}

	if stripped, start, end := stripLine(path); stripped != path {
		// Give an existing path priority over a line suffix.
		if _, statErr := os.Stat(path); statErr != nil {
			path, lstart, lend = stripped, start, end
		}
	}
	path = filepath.Clean(path)

	if info, err := os.Stat(path); err == nil && info.IsDir() {
		lstart, lend = 0, 0
	}

	path, _ = filepath.Abs(path)
	path = resolveSymlinks(path)

	rel, err := filepath.Rel(gitroot, path)
	if err != nil || !filepath.IsLocal(rel) {
		return "", 0, 0
	}

	if rel == "." {
		return "", 0, 0
	}

	return filepath.ToSlash(rel), lstart, lend
}

// resolveSymlinks resolves the deepest existing part of path and preserves any missing suffix.
func resolveSymlinks(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	dir := filepath.Dir(path)
	if dir == path {
		return path
	}
	return filepath.Join(resolveSymlinks(dir), filepath.Base(path))
}

// scpRegex matches SCP-style remotes such as git@github.com:owner/repo.git.
// The username is optional.
var scpRegex = regexp.MustCompile(`^(?:([^@/:\s]+)@)?([\w.-]+):(.*)$`)

// parseRepository extracts the host and repository path from a Git remote.
// Local paths have an empty host.
func parseRepository(remote string) (host string, repo string, err error) {
	// Handle Windows drive letters before URL parsing can interpret them as schemes.
	if filepath.IsAbs(remote) {
		return "", cleanRepo(filepath.ToSlash(remote)), nil
	}

	// For SCP syntax without a username, require a repository path so URL forms reach url.Parse.
	if m := scpRegex.FindStringSubmatch(remote); m != nil &&
		(m[1] != "" || (strings.Contains(m[3], "/") && !strings.HasPrefix(m[3], "//") && !strings.Contains(m[3], "@"))) {
		return m[2], cleanRepo(m[3]), nil
	}

	u, err := url.Parse(remote)
	// url.Parse errors echo the input, which can contain credentials.
	if err != nil || u.Opaque != "" {
		return "", "", errors.New("unable to parse remote url: unsupported format")
	}
	return u.Host, cleanRepo(u.Path), nil
}

// cleanRepo normalizes a remote path and strips its leading slash and .git suffix.
func cleanRepo(p string) string {
	return strings.TrimPrefix(strings.TrimSuffix(path.Clean(p), ".git"), "/")
}

var lineSuffixRegex = regexp.MustCompile(`^[0-9-]+$`)

// stripLine separates a trailing line or range suffix from a path.
func stripLine(arg string) (path string, start int, end int) {
	i := strings.LastIndex(arg, ":")
	if i <= 0 {
		return arg, 0, 0
	}
	path, suffix := arg[:i], arg[i+1:]
	if !lineSuffixRegex.MatchString(suffix) {
		return arg, 0, 0
	}

	before, after, isRange := strings.Cut(suffix, "-")

	start, err := strconv.Atoi(before)
	if err != nil || start < 1 {
		return path, 0, 0
	}
	if !isRange {
		return path, start, 0
	}

	end, err = strconv.Atoi(after)
	if err != nil || end < 1 {
		return path, start, 0
	}
	return path, start, end
}

// maxBareNumberDigits keeps bare numbers below the 7-character commit hash minimum.
const maxBareNumberDigits = 6

var targetNumberRegex = regexp.MustCompile(`^[1-9][0-9]*$`)

var commitSHARegex = regexp.MustCompile(`^[0-9a-f]{7,64}$`)

func parseType(arg string) Type {
	if len(arg) == 0 {
		return Root
	}

	var target Type
	switch {
	case len(arg) <= maxBareNumberDigits && targetNumberRegex.MatchString(arg):
		target = PullRequest
	case commitSHARegex.MatchString(arg):
		target = Commit
	default:
		return Path
	}
	if _, err := os.Stat(arg); !errors.Is(err, os.ErrNotExist) {
		return Path
	}
	return target
}
