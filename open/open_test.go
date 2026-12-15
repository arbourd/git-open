package open

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/arbourd/git-open/gitw"
)

// runGit runs Git in dir with commit signing disabled and clears environment
// variables that could redirect Git to another repository, worktree, or index.
func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	cmd.Env = slices.DeleteFunc(os.Environ(), func(kv string) bool {
		key, _, _ := strings.Cut(kv, "=")
		return key == "GIT_DIR" || key == "GIT_WORK_TREE" || key == "GIT_INDEX_FILE"
	})
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestInBrowserRejectsUnsupportedURLs(t *testing.T) {
	// Keep the opener unavailable even if URL validation regresses.
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("PATH", dir)

	const wantErr = "only http and https URLs with a host can be opened"
	for _, rawURL := range []string{"file:///etc/passwd", "javascript:alert(1)", "http:///path", "http://:80"} {
		if err := InBrowser(rawURL); err == nil || err.Error() != wantErr {
			t.Errorf("InBrowser(%q) returned %v, want %q", rawURL, err, wantErr)
		}
	}
}

func TestGetURL(t *testing.T) {
	homedir, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("cannot get home directory: %v", err)
	}

	// Use a fixed origin so expected URLs are independent of the checkout's remote.
	repo := t.TempDir()
	runGit(t, repo, "init")
	runGit(t, repo, "config", "user.email", "test@example.com")
	runGit(t, repo, "config", "user.name", "Test")
	runGit(t, repo, "remote", "add", "origin", "https://github.com/arbourd/git-open.git")
	runGit(t, repo, "commit", "--allow-empty", "-m", "init")
	pkgDir := filepath.Join(repo, "open")
	if err := os.Mkdir(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"open_test.go", "abcdef1", "212"} {
		if err := os.WriteFile(filepath.Join(pkgDir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(pkgDir)

	cases := map[string]struct {
		arg         string
		target      Type
		ref         string
		expectedURL string
	}{
		"ref with no argument": {
			ref:         "v1.0.0",
			expectedURL: "https://github.com/arbourd/git-open/tree/v1.0.0",
		},
		"ref with file": {
			arg:         "open_test.go:3",
			ref:         "feature/x",
			expectedURL: "https://github.com/arbourd/git-open/tree/feature/x/open/open_test.go#L3",
		},
		"ref with path outside the repo falls back to ref root": {
			arg:         filepath.FromSlash("../../../.."),
			ref:         "v1.0.0",
			expectedURL: "https://github.com/arbourd/git-open/tree/v1.0.0",
		},
		"ref with hex-named file is a path": {
			arg:         "abcdef1",
			ref:         "v1.0.0",
			expectedURL: "https://github.com/arbourd/git-open/tree/v1.0.0/open/abcdef1",
		},
		"no argument": {
			arg:         "",
			expectedURL: "https://github.com/arbourd/git-open",
		},
		"current directory": {
			arg:         ".",
			expectedURL: "https://github.com/arbourd/git-open/tree/%s/open",
		},
		"up one directory": {
			arg:         filepath.FromSlash("../"),
			expectedURL: "https://github.com/arbourd/git-open/tree/%s",
		},
		"file": {
			arg:         "open_test.go",
			expectedURL: "https://github.com/arbourd/git-open/tree/%s/open/open_test.go",
		},
		"existing numbered file": {
			arg:         "212",
			expectedURL: "https://github.com/arbourd/git-open/tree/%s/open/212",
		},
		"bare number": {
			arg:         "1",
			expectedURL: "https://github.com/arbourd/git-open/pull/1",
		},
		"forced missing numbered path with a ref": {
			arg:         "42",
			target:      Path,
			ref:         "v1.0.0",
			expectedURL: "https://github.com/arbourd/git-open/tree/v1.0.0/open/42",
		},
		"forced path with missing hex name": {
			arg:         "cafe123",
			target:      Path,
			expectedURL: "https://github.com/arbourd/git-open/tree/%s/open/cafe123",
		},
		"forced path with line": {
			arg:         "open_test.go:10",
			target:      Path,
			expectedURL: "https://github.com/arbourd/git-open/tree/%s/open/open_test.go#L10",
		},
		"commit sha": {
			arg:         "7605d91",
			expectedURL: "https://github.com/arbourd/git-open/commit/7605d91",
		},
		"hex-named file": {
			arg:         "abcdef1",
			expectedURL: "https://github.com/arbourd/git-open/tree/%s/open/abcdef1",
		},
		"out of git dir absolute path": {
			arg:         filepath.FromSlash(homedir),
			expectedURL: "https://github.com/arbourd/git-open/tree/%s",
		},
		"file with line": {
			arg:         "open_test.go:3",
			expectedURL: "https://github.com/arbourd/git-open/tree/%s/open/open_test.go#L3",
		},
		"file with line range": {
			arg:         "open_test.go:3-10",
			expectedURL: "https://github.com/arbourd/git-open/tree/%s/open/open_test.go#L3-L10",
		},
		"missing path with line is kept": {
			arg:         "missing.go:10",
			expectedURL: "https://github.com/arbourd/git-open/tree/%s/open/missing.go#L10",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ref, err := gitw.CurrentRef("")
			if err != nil {
				t.Fatalf("Unable to get local ref for test: %v", err)
			}

			expectedURL := c.expectedURL
			if strings.Count(c.expectedURL, "%s") == 1 {
				expectedURL = fmt.Sprintf(c.expectedURL, ref)
			}

			url, err := GetURL(c.arg, c.target, c.ref, "")
			if err != nil {
				t.Fatalf("unexpected error:\n\t(GOT): %#v\n\t(WNT): nil", err)
			}
			if url != expectedURL {
				t.Fatalf("unexpected url:\n\t(GOT): %#v\n\t(WNT): %#v", url, expectedURL)
			}
		})
	}
}

func TestGetURLNoCommits(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/example/repo.git")
	t.Chdir(dir)

	for name, c := range map[string]struct {
		arg    string
		target Type
		want   string
	}{
		"root":         {"", Auto, "https://github.com/example/repo"},
		"commit":       {"7605d91", Commit, "https://github.com/example/repo/commit/7605d91"},
		"pull request": {"1", PullRequest, "https://github.com/example/repo/pull/1"},
		"issue":        {"1", Issue, "https://github.com/example/repo/issues/1"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := GetURL(c.arg, c.target, "", "")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestGetURLNumberedTargets(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(dir, ".gitconfig"))
	runGit(t, dir, "init", "--bare")
	runGit(t, dir, "remote", "add", "fork", "https://gitlab.com/group/project.git")
	if err := os.WriteFile(filepath.Join(dir, "212"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	for name, c := range map[string]struct {
		arg     string
		target  Type
		ref     string
		wantURL string
		wantErr string
	}{
		"explicit pull request takes priority over a path": {
			arg: "212", target: PullRequest, wantURL: "https://gitlab.com/group/project/-/merge_requests/212",
		},
		"explicit issue takes priority over a path": {
			arg: "212", target: Issue, wantURL: "https://gitlab.com/group/project/-/issues/212",
		},
		"pull request with leading zero": {
			arg: "042", target: PullRequest, wantErr: `invalid pull request number: "042"`,
		},
		"issue with hash prefix": {
			arg: "#42", target: Issue, wantErr: `invalid issue number: "#42"`,
		},
		"issue with empty value": {
			target: Issue, wantErr: `invalid issue number: ""`,
		},
		"bare number with ref": {
			arg: "999999", target: Auto, ref: "main", wantErr: "a ref cannot be combined with a pull request",
		},
		"pull request with ref": {
			arg: "42", target: PullRequest, ref: "main", wantErr: "a ref cannot be combined with a pull request",
		},
		"issue with ref": {
			arg: "42", target: Issue, ref: "main", wantErr: "a ref cannot be combined with an issue",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := GetURL(c.arg, c.target, c.ref, "fork")
			if c.wantErr != "" {
				if err == nil || err.Error() != c.wantErr {
					t.Fatalf("got error %v, want %q", err, c.wantErr)
				}
				return
			}
			if err != nil || got != c.wantURL {
				t.Fatalf("got %q, %v; want %q", got, err, c.wantURL)
			}
		})
	}
}

func TestGetURLForcedCommit(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/example/repo.git")
	const sha = "7605d91"
	if err := os.WriteFile(filepath.Join(dir, sha), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	got, err := GetURL(sha, Commit, "", "")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://github.com/example/repo/commit/" + sha
	if got != want {
		t.Fatalf("GetURL returned %q, want %q", got, want)
	}
}

func TestGetURLRefWithCommit(t *testing.T) {
	const wantErr = "a ref cannot be combined with a commit"
	for name, target := range map[string]Type{"auto": Auto, "commit": Commit} {
		t.Run(name, func(t *testing.T) {
			_, err := GetURL("7605d91", target, "v1.0.0", "")
			if err == nil || err.Error() != wantErr {
				t.Fatalf("got %v, want %s", err, wantErr)
			}
		})
	}
}

func TestGetURLErrors(t *testing.T) {
	cases := map[string]struct {
		arg     string
		target  Type
		setup   func(t *testing.T, dir string)
		wantErr string
	}{
		"not a git repository": {
			setup:   func(t *testing.T, dir string) {},
			wantErr: "not a git repository",
		},
		"invalid forced commit": {
			arg:     "HEAD",
			target:  Commit,
			setup:   func(t *testing.T, dir string) { runGit(t, dir, "init") },
			wantErr: `invalid commit: "HEAD"`,
		},
		"local remote": {
			setup: func(t *testing.T, dir string) {
				runGit(t, dir, "init")
				runGit(t, dir, "config", "user.email", "test@example.com")
				runGit(t, dir, "config", "user.name", "Test")
				runGit(t, dir, "remote", "add", "origin", filepath.Join(t.TempDir(), "local", "repo"))
				runGit(t, dir, "commit", "--allow-empty", "-m", "init")
			},
			wantErr: "local remotes are not supported",
		},
		"unsupported provider": {
			setup: func(t *testing.T, dir string) {
				runGit(t, dir, "init")
				runGit(t, dir, "config", "user.email", "test@example.com")
				runGit(t, dir, "config", "user.name", "Test")
				runGit(t, dir, "remote", "add", "origin", "https://unknown.example.com/user/repo.git")
				runGit(t, dir, "commit", "--allow-empty", "-m", "init")
			},
			wantErr: `unable to find provider for: "unknown.example.com"`,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			c.setup(t, dir)
			t.Chdir(dir)

			_, err := GetURL(c.arg, c.target, "", "")
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("unexpected error:\n\t(GOT): %q\n\t(WNT): contains %q", err.Error(), c.wantErr)
			}
		})
	}
}

func TestGetURLRemote(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "remote", "add", "origin", "https://github.com/example/repo.git")
	runGit(t, dir, "remote", "add", "fork", "https://gitlab.com/someone/repo.git")
	runGit(t, dir, "commit", "--allow-empty", "-m", "init")
	t.Chdir(dir)

	if _, err := GetURL("", Auto, "", "nope"); err == nil || !strings.Contains(err.Error(), `no such remote: "nope"`) {
		t.Fatalf("unexpected error for unknown remote: %v", err)
	}

	for _, c := range []struct{ ref, remote, want string }{
		{"", "", "https://github.com/example/repo"},
		{"", "fork", "https://gitlab.com/someone/repo"},
		{"v1", "fork", "https://gitlab.com/someone/repo/-/tree/v1"},
	} {
		url, err := GetURL("", Auto, c.ref, c.remote)
		if err != nil {
			t.Fatalf("remote %q: unexpected error: %v", c.remote, err)
		}
		if url != c.want {
			t.Fatalf("remote %q, ref %q:\n\t(GOT): %#v\n\t(WNT): %#v", c.remote, c.ref, url, c.want)
		}
	}
}

func TestGetURLBareRepo(t *testing.T) {
	mainDir := t.TempDir()
	bareDir := t.TempDir()

	runGit(t, mainDir, "init")
	runGit(t, mainDir, "config", "user.email", "test@example.com")
	runGit(t, mainDir, "config", "user.name", "Test")
	runGit(t, mainDir, "remote", "add", "origin", "https://github.com/example/repo.git")
	runGit(t, mainDir, "commit", "--allow-empty", "-m", "init")
	runGit(t, mainDir, "clone", "--bare", mainDir, bareDir)
	runGit(t, bareDir, "remote", "set-url", "origin", "https://github.com/example/repo.git")

	t.Chdir(bareDir)

	url, err := GetURL("", Auto, "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if url != "https://github.com/example/repo" {
		t.Fatalf("unexpected url:\n\t(GOT): %#v\n\t(WNT): %#v", url, "https://github.com/example/repo")
	}
}

func TestGetURLWorktree(t *testing.T) {
	mainDir := t.TempDir()
	worktreeDir := filepath.Join(t.TempDir(), "wt")

	runGit(t, mainDir, "init")
	runGit(t, mainDir, "config", "user.email", "test@example.com")
	runGit(t, mainDir, "config", "user.name", "Test")
	runGit(t, mainDir, "remote", "add", "origin", "https://github.com/example/repo.git")
	runGit(t, mainDir, "commit", "--allow-empty", "-m", "init")
	runGit(t, mainDir, "worktree", "add", "--detach", worktreeDir)

	if err := os.WriteFile(filepath.Join(worktreeDir, "file.txt"), []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	t.Chdir(worktreeDir)

	ref, err := gitw.CurrentRef(worktreeDir)
	if err != nil {
		t.Fatalf("unable to get ref: %v", err)
	}

	cases := map[string]struct {
		arg         string
		expectedURL string
	}{
		"root": {
			arg:         "",
			expectedURL: "https://github.com/example/repo",
		},
		"path": {
			arg:         "file.txt",
			expectedURL: fmt.Sprintf("https://github.com/example/repo/tree/%s/file.txt", ref),
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			url, err := GetURL(c.arg, Auto, "", "")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if url != c.expectedURL {
				t.Fatalf("unexpected url:\n\t(GOT): %#v\n\t(WNT): %#v", url, c.expectedURL)
			}
		})
	}
}

func TestParseRepository(t *testing.T) {
	type testCase struct {
		remote       string
		expectedHost string
		expectedPath string
		wantErr      bool
	}
	cases := map[string]testCase{
		"https protocol": {
			remote:       "https://github.com/arbourd/git-open",
			expectedHost: "github.com",
			expectedPath: "arbourd/git-open",
		},
		"https with .git suffix": {
			remote:       "https://github.com/arbourd/git-open.git",
			expectedHost: "github.com",
			expectedPath: "arbourd/git-open",
		},
		"https with extra slashes": {
			remote:       "https://github.com////arbourd/git-open.git",
			expectedHost: "github.com",
			expectedPath: "arbourd/git-open",
		},
		"ssh protocol": {
			remote:       "git@github.com:arbourd/git-open.git",
			expectedHost: "github.com",
			expectedPath: "arbourd/git-open",
		},
		"git protocol": {
			remote:       "git://github.com/arbourd/git-open.git",
			expectedHost: "github.com",
			expectedPath: "arbourd/git-open",
		},
		"invalid url": {
			remote:  "github/arbourd/git-open.git%x",
			wantErr: true,
		},
		"local absolute path": {
			remote:       "/Users/dylan/repo",
			expectedHost: "",
			expectedPath: "Users/dylan/repo",
		},
		"local relative path": {
			remote:       "../repo",
			expectedHost: "",
			expectedPath: "../repo",
		},
		"ssh url with port": {
			remote:       "ssh://git@example.com:2222/owner/repo.git",
			expectedHost: "example.com:2222",
			expectedPath: "owner/repo",
		},
		"scp hyphenated user": {
			remote:       "my-user@git.example.com:owner/repo.git",
			expectedHost: "git.example.com",
			expectedPath: "owner/repo",
		},
		"scp dotted user": {
			remote:       "git.svc@example.com:owner/repo",
			expectedHost: "example.com",
			expectedPath: "owner/repo",
		},
		"scp without user": {
			remote:       "github.com:owner/repo.git",
			expectedHost: "github.com",
			expectedPath: "owner/repo",
		},
		"opaque url": {
			remote:  "user:pw@host:owner/repo",
			wantErr: true,
		},
		"opaque mailto": {
			remote:  "mailto:x",
			wantErr: true,
		},
		"scp without user or slash is opaque": {
			remote:  "host:repo",
			wantErr: true,
		},
		"scp ipv6 host is unsupported": {
			remote:  "git@[::1]:owner/repo",
			wantErr: true,
		},
		"scp with leading slash path": {
			remote:       "git@host:/owner/repo.git",
			expectedHost: "host",
			expectedPath: "owner/repo",
		},
		"file url with host": {
			remote:       "file://host/owner/repo.git",
			expectedHost: "host",
			expectedPath: "owner/repo",
		},
		"https url with userinfo falls through scp": {
			remote:       "https://user:pw@host/owner/repo",
			expectedHost: "host",
			expectedPath: "owner/repo",
		},
	}
	if runtime.GOOS == "windows" {
		cases["windows drive path"] = testCase{
			remote:       `C:\Users\dylan\repo`,
			expectedHost: "",
			expectedPath: "C:/Users/dylan/repo",
		}
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			host, path, err := parseRepository(c.remote)
			if err != nil && !c.wantErr {
				t.Fatalf("unexpected error:\n\t(GOT): %s\n\t(WNT): nil", err)
			} else if err == nil && c.wantErr {
				t.Fatalf("expected error:\n\t(GOT): nil")
			} else if host != c.expectedHost {
				t.Fatalf("unexpected host:\n\t(GOT): %#v\n\t(WNT): %#v", host, c.expectedHost)
			} else if path != c.expectedPath {
				t.Fatalf("unexpected path:\n\t(GOT): %#v\n\t(WNT): %#v", path, c.expectedPath)
			}
		})
	}
}

func TestParseRepositoryInvalidRemoteOmitsCredentials(t *testing.T) {
	_, _, err := parseRepository("https://dummy-user:dummy-password@example.com/%zz")
	if err == nil {
		t.Fatal("expected an error for a malformed remote")
	}
	if strings.Contains(err.Error(), "dummy-user") || strings.Contains(err.Error(), "dummy-password") {
		t.Error("error exposes remote credentials")
	}
}

func TestParseType(t *testing.T) {
	cases := map[string]struct {
		arg          string
		expectedType Type
	}{
		"empty argument": {
			arg:          "",
			expectedType: Root,
		},
		"long commit sha": {
			arg:          "7605d912812a5cdc58dc9415026750b43c33928b",
			expectedType: Commit,
		},
		"short commit sha": {
			arg:          "7605d91",
			expectedType: Commit,
		},
		"too short commit sha": {
			arg:          "7a",
			expectedType: Path,
		},
		"six digit number":         {arg: "999999", expectedType: PullRequest},
		"seven digit number":       {arg: "1000000", expectedType: Commit},
		"zero":                     {arg: "0", expectedType: Path},
		"number with leading zero": {arg: "042", expectedType: Path},
		"commit sha as a folder": {
			arg:          "7605d91/example.txt",
			expectedType: Path,
		},
		"invalid commit sha": {
			arg:          "7605d91xyz",
			expectedType: Path,
		},
		"path": {
			arg:          "open_test.go",
			expectedType: Path,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			rtype := parseType(c.arg)
			if rtype != c.expectedType {
				t.Fatalf("unexpected type:\n\t(GOT): %#v\n\t(WNT): %#v", rtype, c.expectedType)
			}
		})
	}
}

func TestParseTypeStatError(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs Unix permissions as a non-root user")
	}
	t.Chdir(t.TempDir())
	// Stat through an unsearchable folder fails with a permission error.
	if err := os.Mkdir("locked", 0); err != nil {
		t.Fatal(err)
	}

	const arg = "212"
	if err := os.Symlink(filepath.Join("locked", "file"), arg); err != nil {
		t.Fatal(err)
	}
	if got := parseType(arg); got != Path {
		t.Errorf("parseType(%q) = %#v, want Path", arg, got)
	}
}

func TestStripLine(t *testing.T) {
	cases := map[string]struct {
		arg           string
		expectedPath  string
		expectedStart int
		expectedEnd   int
	}{
		"no line suffix": {
			arg:          "main.go",
			expectedPath: "main.go",
		},
		"single line": {
			arg:           "main.go:3",
			expectedPath:  "main.go",
			expectedStart: 3,
		},
		"line range": {
			arg:           "main.go:3-10",
			expectedPath:  "main.go",
			expectedStart: 3,
			expectedEnd:   10,
		},
		"multiple colons splits on the last one": {
			arg:           "a:b:3",
			expectedPath:  "a:b",
			expectedStart: 3,
		},
		"trailing colon falls back to full arg": {
			arg:          "main.go:",
			expectedPath: "main.go:",
		},
		"no path before colon falls back to full arg": {
			arg:          ":3",
			expectedPath: ":3",
		},
		"non-numeric suffix falls back to full arg": {
			arg:          "main.go:abc",
			expectedPath: "main.go:abc",
		},
		"non-numeric range end falls back to full arg": {
			arg:          "main.go:5-abc",
			expectedPath: "main.go:5-abc",
		},
		"windows absolute path with no line suffix falls back to full arg": {
			arg:          `C:\Example\file.txt`,
			expectedPath: `C:\Example\file.txt`,
		},
		"windows absolute path with line range": {
			arg:           `C:\Example\file.txt:5-10`,
			expectedPath:  `C:\Example\file.txt`,
			expectedStart: 5,
			expectedEnd:   10,
		},
		"trailing hyphen falls back to start": {
			arg:           "main.go:3-",
			expectedPath:  "main.go",
			expectedStart: 3,
		},
		"line zero drops to path": {
			arg:          "main.go:0",
			expectedPath: "main.go",
		},
		"range end zero falls back to start": {
			arg:           "main.go:5-0",
			expectedPath:  "main.go",
			expectedStart: 5,
		},
		"range start zero drops to path": {
			arg:          "main.go:0-10",
			expectedPath: "main.go",
		},
		"reversed range is allowed": {
			arg:           "main.go:10-3",
			expectedPath:  "main.go",
			expectedStart: 10,
			expectedEnd:   3,
		},
		"negative start drops to path": {
			arg:          "main.go:-1-5",
			expectedPath: "main.go",
		},
		"equal range": {
			arg:           "main.go:5-5",
			expectedPath:  "main.go",
			expectedStart: 5,
			expectedEnd:   5,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			path, start, end := stripLine(c.arg)
			if path != c.expectedPath || start != c.expectedStart || end != c.expectedEnd {
				t.Fatalf("unexpected result:\n\t(GOT): path=%#v start=%#v end=%#v\n\t(WNT): path=%#v start=%#v end=%#v",
					path, start, end, c.expectedPath, c.expectedStart, c.expectedEnd)
			}
		})
	}
}

func TestParsePathMissingUnderSymlink(t *testing.T) {
	root := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(root, link); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
	gitroot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}

	path, _, _ := parsePath(filepath.Join(link, "gone.go"), gitroot)
	if path != "gone.go" {
		t.Fatalf("unexpected result:\n\t(GOT): path=%#v\n\t(WNT): path=%#v", path, "gone.go")
	}
}

func TestParsePath(t *testing.T) {
	gitroot, err := gitw.Toplevel(".")
	if err != nil {
		panic("not a git repository")
	}

	cases := map[string]struct {
		path          string
		expectedPath  string
		expectedStart int
		expectedEnd   int
	}{
		"empty argument": {
			path:         "",
			expectedPath: "",
		},
		"current directory": {
			path:         ".",
			expectedPath: "open",
		},
		"local file": {
			path:         "open_test.go",
			expectedPath: "open/open_test.go",
		},
		"local file with line": {
			path:          "open_test.go:3",
			expectedPath:  "open/open_test.go",
			expectedStart: 3,
		},
		"relative file": {
			path:         filepath.FromSlash("../LICENSE"),
			expectedPath: "LICENSE",
		},
		"relative file with unclean path": {
			path:         filepath.FromSlash(".././/LICENSE"),
			expectedPath: "LICENSE",
		},
		"in-repo name starting with dots": {
			path:         filepath.Join(gitroot, "..foo"),
			expectedPath: "..foo",
		},
		"out of git root": {
			path:         filepath.FromSlash("../../../.."),
			expectedPath: "",
		},
		"file does not exist is kept": {
			path:         "README.txt",
			expectedPath: "open/README.txt",
		},
		"file does not exist with line is kept": {
			path:          "gone.go:3",
			expectedPath:  "open/gone.go",
			expectedStart: 3,
		},
		"missing directory with trailing slash and line is kept": {
			path:          filepath.FromSlash("nonexistent/:42"),
			expectedPath:  "open/nonexistent",
			expectedStart: 42,
		},
		"out of git root, missing path": {
			path:         filepath.FromSlash("../../../../gone.go"),
			expectedPath: "",
		},
		"path walks through a file is kept": {
			path:         filepath.FromSlash("open_test.go/foo"),
			expectedPath: "open/open_test.go/foo",
		},
		"git root with line is dropped": {
			path:         filepath.FromSlash("../:5"),
			expectedPath: "",
		},
		"directory with line is dropped": {
			path:         filepath.FromSlash("../open:5"),
			expectedPath: "open",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			path, start, end := parsePath(c.path, gitroot)
			if path != c.expectedPath || start != c.expectedStart || end != c.expectedEnd {
				t.Fatalf("unexpected result:\n\t(GOT): path=%#v start=%#v end=%#v\n\t(WNT): path=%#v start=%#v end=%#v",
					path, start, end, c.expectedPath, c.expectedStart, c.expectedEnd)
			}
		})
	}
}
