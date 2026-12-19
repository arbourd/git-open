// Package gittest builds disposable, isolated git repositories for tests.
package gittest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Repo is a real, disposable git repository used for tests.
type Repo struct {
	Dir string
}

// New creates an isolated repository with a single initial commit.
func New(t testing.TB) *Repo {
	t.Helper()
	isolate(t)
	dir := t.TempDir()
	runIn(t, dir, "init")
	runIn(t, dir, "commit", "--allow-empty", "-m", "initial commit")
	return &Repo{Dir: dir}
}

// Subdir creates a directory inside r.
func (r *Repo) Subdir(t testing.TB, name string) string {
	t.Helper()
	dir := filepath.Join(r.Dir, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// Git runs git in r and returns trimmed stdout.
func (r *Repo) Git(t testing.TB, args ...string) string {
	t.Helper()
	return strings.TrimSpace(runIn(t, r.Dir, args...))
}

func isolate(t testing.TB) {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "git-open tests")
	t.Setenv("GIT_AUTHOR_EMAIL", "git-open-tests@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "git-open tests")
	t.Setenv("GIT_COMMITTER_EMAIL", "git-open-tests@example.com")
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	// Stop Git discovery at the common test directory to exclude the host repository.
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(home))
	for _, k := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR"} {
		// Setenv first so the original value is restored when the test ends.
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("gittest: %v", err)
		}
	}
}

func runIn(t testing.TB, dir string, args ...string) string {
	t.Helper()

	var stdout, stderr strings.Builder
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		output := stdout.String() + stderr.String()
		t.Fatalf("gittest: git %s (in %s): %v\n%s", strings.Join(args, " "), dir, err, output)
	}
	return stdout.String()
}
