package gitw

import (
	"fmt"
	"strings"

	"github.com/ldez/go-git-cmd-wrapper/v2/config"
	"github.com/ldez/go-git-cmd-wrapper/v2/git"
	"github.com/ldez/go-git-cmd-wrapper/v2/revparse"
	"github.com/ldez/go-git-cmd-wrapper/v2/types"
)

// cwd adds -C <path> when path is non-empty. An empty path uses the current directory.
func cwd(path string) types.Option {
	if path == "" {
		return func(*types.Cmd) {}
	}

	return func(g *types.Cmd) {
		g.AddBaseOptions("-C")
		g.AddBaseOptions(path)
	}
}

// AbsoluteGitDir returns the absolute path to the Git directory for the repository at path.
func AbsoluteGitDir(path string) (string, error) {
	// git -C <path> rev-parse --absolute-git-dir
	out, err := git.RevParse(cwd(path), revparse.AbsoluteGitDir)
	return strings.TrimSpace(out), err
}

// Toplevel returns the working tree root for the repository at path.
func Toplevel(path string) (string, error) {
	// git -C <path> rev-parse --show-toplevel
	out, err := git.RevParse(cwd(path), revparse.ShowToplevel)
	return strings.TrimSpace(out), err
}

// RemoteURL returns the URL for a remote in the repository at path.
// An empty remote selects Git's default.
func RemoteURL(path, remote string) (string, error) {
	if remote != "" {
		// Use remote get-url to reject names absent from the remote configuration.
		// git -C <path> remote get-url -- <remote>
		out, err := git.Raw("remote", cwd(path), func(g *types.Cmd) {
			g.AddOptions("get-url")
			g.AddOptions("--")
			g.AddOptions(remote)
		})
		if err != nil {
			return "", fmt.Errorf("no such remote: %q", remote)
		}
		return strings.TrimSpace(out), nil
	}

	// git -C <path> ls-remote --get-url
	out, err := git.Raw("ls-remote", cwd(path), func(g *types.Cmd) {
		g.AddOptions("--get-url")
	})
	return strings.TrimSpace(out), err
}

// CurrentRef returns the current branch name for the repository at path,
// or the full commit SHA if HEAD is detached.
func CurrentRef(path string) (string, error) {
	// git -C <path> rev-parse --abbrev-ref HEAD
	out, err := git.RevParse(cwd(path), revparse.AbbrevRef(""), revparse.Args("HEAD"))
	if err != nil {
		return "", err
	}

	ref := strings.TrimSpace(out)
	if ref == "HEAD" {
		// git -C <path> rev-parse HEAD
		out, err = git.RevParse(cwd(path), revparse.Args("HEAD"))
		return strings.TrimSpace(out), err
	}

	return ref, nil
}

// ConfigGetRegexp returns trimmed git config output for all keys matching pattern.
// Results follow Git's config order, so callers can use the last value for repeated keys.
func ConfigGetRegexp(pattern string) string {
	// git config --get-regexp <pattern>
	out, _ := git.Config(config.GetRegexp(pattern, ""))
	return strings.TrimSpace(out)
}
