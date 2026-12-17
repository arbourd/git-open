package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestShellCompletion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell completions are not supported on Windows")
	}
	cases := []struct {
		line, want, reject, skip, only string
	}{
		{line: "git-open --", want: "--path --commit --pr --mr --issue --ref --remote --help --version --no-browser"},
		{line: "git open --no", want: "--no-browser"},
		{line: "git -C nested open --pa", want: "--path"},
		{line: "git-open completion-p", want: "completion-probe.txt"},
		{line: "git-open --path completion-p", want: "completion-probe.txt"},
		{line: "git-open --path=completion-p", want: "completion-probe.txt"},
		{line: "git-open --ref feature-p", want: "feature-probe", reject: "heads/feature-probe tags/feature-probe"},
		{line: "git open -r release-p", want: "release-probe"},
		{line: "git-open --remote upstream-p", want: "upstream-probe"},
		{line: "git-open --ref=feature-p", want: "feature-probe"},
		{line: "git-open --remote=upstream-p", want: "upstream-probe"},
		{line: "git open -R upstream-p", want: "upstream-probe"},
		{line: "git -C nested open --remote nested-p", want: "nested-probe", skip: "fish"}, // Fish drops Git’s -C option.
		{line: "git -c core.worktree=nested open --remote upstream-p", reject: "upstream-probe", skip: "fish"},
		{line: "git-open --ref completion-p", reject: "completion-probe.txt"},
		{line: "git-open --issue 12 --pa", reject: "--path"},
		{line: "git-open -- completion-p", want: "completion-probe.txt"},
		{line: "git -C nested open --path nested-p", want: "nested-probe.txt", skip: "fish"}, // Fish drops Git’s -C option.
		{line: "git-open abc= --no", want: "--no-browser", only: "bash"},
		{line: "git-open abc=de", want: "demo.txt", only: "bash"},
		{line: "git-open --path=abc:de", want: "demo.txt", only: "bash"},
		{line: "git -C nested open --path sub", want: "subfolder/", only: "bash"},
		{line: "git-open abc=", want: "demo.txt", only: "bash"},
	}
	source, dir := completionEnv(t)
	cdpath := t.TempDir()
	if err := os.Mkdir(filepath.Join(cdpath, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CDPATH", cdpath)

	for _, shell := range []string{"bash", "fish", "zsh"} {
		t.Run(shell, func(t *testing.T) {
			if _, err := exec.LookPath(shell); err != nil {
				t.Fatalf("completion tests require %s: %v", shell, err)
			}
			if shell == "bash" {
				cmd := exec.CommandContext(t.Context(), shell, "--noprofile", "--norc", "-c", "(( BASH_VERSINFO[0] >= 4 ))")
				cmd.Env = append(cmd.Environ(), "BASH_ENV=")
				if err := cmd.Run(); err != nil {
					t.Fatalf("completion tests require Bash 4 or later: %v", err)
				}
			}
			for _, tc := range cases {
				if shell == tc.skip || (tc.only != "" && shell != tc.only) {
					continue
				}
				t.Run(tc.line, func(t *testing.T) {
					got := shellCompletion(t, shell, source, dir, tc.line)
					for want := range strings.FieldsSeq(tc.want) {
						if !got[want] {
							t.Errorf("missing %q in %v", want, got)
						}
					}
					for reject := range strings.FieldsSeq(tc.reject) {
						if got[reject] {
							t.Errorf("unexpected %q in %v", reject, got)
						}
					}
				})
			}
		})
	}

	t.Run("bash-readline", func(t *testing.T) {
		for _, name := range []string{"feature-probe", "upstream-probe", "folder space"} {
			if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, "folder space", "a=b.txt"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct{ line, want string }{
			{"git-open --ref feature-p", "--ref\nfeature-probe"},
			{"git-open --ref=feature-p", "--ref=feature-probe"},
			{"git-open --ref unsafe", "--ref\nunsafe;probe"},
			{"git-open --ref 'unsafe", "--ref\nunsafe;probe"},
			{"git-open --ref 'feature-p", "--ref\nfeature-probe"},
			{"git-open --ref fea'ture-p", "--ref\nfeature-probe"},
			{"git-open --ref \"apost'", "--ref\napost'probe"},
			{"git-open --remote upstream-p", "--remote\nupstream-probe"},
			{"git-open --path feature-p", "--path\nfeature-probe/"},
			{"git-open space", "space name.txt"},
			{"git-open 'spa", "space name.txt"},
			{"git-open $'spa", "space name.txt"},
			{"git-open $'\\x73pa", "space name.txt"},
			{"git-open folder\\ space/a=", "folder space/a=b.txt"},
		} {
			t.Run(tc.line, func(t *testing.T) {
				got := shellCompletionOutput(t, "bash-readline", source, dir, tc.line)
				want := tc.want + "\n"
				if got != want {
					t.Errorf("arguments = %q, want %q", got, want)
				}
			})
		}
	})
}

func completionEnv(t *testing.T) (string, string) {
	t.Helper()
	source, err := filepath.Abs("completions")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "nested", "subfolder"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"completion-probe.txt", "nested/nested-probe.txt", "space name.txt", "abc=demo.txt", "abc:demo.txt"} {
		if err := os.WriteFile(filepath.Join(dir, path), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, args := range [][]string{
		{"init", "-q"},
		{"-c", "user.name=Completion", "-c", "user.email=completion@example.invalid", "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-qm", "initial"},
		{"branch", "feature-probe"},
		{"tag", "feature-probe"},
		{"tag", "release-probe"},
		{"tag", "unsafe;probe"},
		{"tag", "apost'probe"},
		{"remote", "add", "upstream-probe", "https://example.invalid/repo"},
		{"-C", "nested", "init", "-q"},
		{"-C", "nested", "remote", "add", "nested-probe", "https://example.invalid/nested"},
	} {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "zsh-setup"), []byte(zshCompletionSetup), 0600); err != nil {
		t.Fatal(err)
	}

	// Fish loads external command completions only if the command is on PATH.
	binDir := t.TempDir()
	bin := filepath.Join(binDir, "git-open")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build git-open: %v\n%s", err, out)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	return source, dir
}

func shellCompletion(t *testing.T, shell, source, dir, line string) map[string]bool {
	t.Helper()
	out := shellCompletionOutput(t, shell, source, dir, line)
	matches := make(map[string]bool)
	for line := range strings.Lines(out) {
		candidate, _, _ := strings.Cut(strings.TrimSpace(line), "\t")
		candidate = strings.Trim(candidate, "'\"")
		candidate = strings.TrimPrefix(candidate, "--path=")
		candidate = strings.TrimPrefix(candidate, "--ref=")
		candidate = strings.TrimPrefix(candidate, "--remote=")
		candidate = strings.TrimPrefix(candidate, "./")
		if candidate == "" {
			continue
		}
		if matches[candidate] {
			t.Errorf("duplicate completion %q", candidate)
		}
		matches[candidate] = true
	}
	return matches
}

func shellCompletionOutput(t *testing.T, shell, source, dir, line string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	ext, executable := shell, shell
	var args []string
	switch shell {
	case "bash":
		args = []string{"--noprofile", "--norc", "-c", bashCompletion}
	case "bash-readline":
		ext, executable = "bash", "zsh"
		args = []string{"-dfc", bashReadlineCompletion}
	case "fish":
		args = []string{"--no-config", "-c", fishCompletion}
	case "zsh":
		args = []string{"-dfc", zshCompletion}
	default:
		t.Fatalf("unsupported shell %q", shell)
	}
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(),
		"HOME="+dir, "XDG_CONFIG_HOME="+dir, "XDG_CACHE_HOME="+dir, "XDG_DATA_HOME="+dir,
		"ZDOTDIR="+dir, "BASH_ENV=", "TERM=dumb",
		"COMPLETION_DIRECTORY="+source,
		"COMPLETION_SCRIPT="+filepath.Join(source, "git-open."+ext),
		"COMPLETION_SETUP="+filepath.Join(dir, "zsh-setup"),
		"COMPLETION_OUTPUT="+filepath.Join(t.TempDir(), "completion-output"),
		"COMPLETION_LINE="+line,
	)
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			t.Fatalf("%s: %v", shell, ctx.Err())
		}
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			t.Fatalf("%s: %v\n%s\n%s", shell, err, out, exit.Stderr)
		}
		t.Fatalf("%s: %v", shell, err)
	}
	return string(out)
}

// Bash exposes completion state only in an interactive Readline callback.
// Set the same word and wrapper state before calling the registered function.
const bashCompletion = `source "$COMPLETION_SCRIPT" || exit
COMP_LINE=$COMPLETION_LINE
COMP_POINT=${#COMP_LINE}
read -r -a COMP_WORDS <<< "$COMPLETION_LINE"
if [[ ${COMP_WORDS[0]} != git ]]; then
    # Split on "=" and ":" like COMP_WORDBREAKS. Git's helper rejoins these words itself.
    split=()
    for word in "${COMP_WORDS[@]}"; do
        while [[ $word == *[=:]* ]]; do
            before=${word%%[=:]*}
            rest=${word#"$before"}
            [[ -n $before ]] && split+=("$before")
            split+=("${rest:0:1}")
            word=${rest:1}
        done
        [[ -n $word ]] && split+=("$word")
    done
    COMP_WORDS=("${split[@]}")
fi
if [[ $COMPLETION_LINE == *" " ]]; then COMP_WORDS+=(""); fi
COMP_CWORD=$((${#COMP_WORDS[@]} - 1))
if [[ ${COMP_WORDS[0]} == git ]]; then
    words=("${COMP_WORDS[@]}")
    cword=$COMP_CWORD
    __git_cmd_idx=1
    if [[ ${words[1]} == -c ]]; then
        __git_cmd_idx=3
    elif [[ ${words[1]} == -C ]]; then
        __git_cmd_idx=3
        __git_C_args=("-C" "${words[2]}")
    fi
else
    complete -p "${COMP_WORDS[0]}" >/dev/null || exit
fi
_git_open
printf '%s\n' "${COMPREPLY[@]}"`

// Run a real Bash Readline callback and record the completed arguments.
const bashReadlineCompletion = `zmodload zsh/zpty
zpty -b completion bash --noprofile --norc -i
zpty -w completion 'source "$COMPLETION_SCRIPT" || exit
git-open() {
    printf "%s\n" "$@" __completion_done__ >> "$COMPLETION_OUTPUT"
}
echo __completion_ready__ > "$COMPLETION_OUTPUT"'
completion_input="$COMPLETION_LINE"$'\t\n'
` + ptyCompletion

const ptyCompletion = `for marker in __completion_ready__ __completion_done__; do
    for (( attempt=0; attempt<250; attempt++ )); do
        if [[ -f $COMPLETION_OUTPUT && $(< "$COMPLETION_OUTPUT") == *$marker* ]]; then
            break
        fi
        while zpty -r completion ignored; do :; done
        sleep .02
    done
    if (( attempt == 250 )); then
        print -u2 -- "Timed out waiting for $marker"
        exit 1
    fi
    if [[ $marker == __completion_ready__ ]]; then
        zpty -w -n completion "$completion_input"
    fi
done
while IFS= read -r candidate; do
    [[ $candidate == __completion_* ]] || print -r -- "$candidate"
done < "$COMPLETION_OUTPUT"`

const fishCompletion = `set -p fish_complete_path "$COMPLETION_DIRECTORY"
complete --do-complete "$COMPLETION_LINE"`

// Use the same completion widgets as an interactive Zsh session.
const zshCompletion = `zmodload zsh/zpty
zpty -b completion zsh -df
zpty -w completion 'source "$COMPLETION_SETUP"'
completion_input=$'\x18'
` + ptyCompletion

const zshCompletionSetup = `
autoload -Uz compinit
# Ignore insecure completion paths so compinit cannot prompt in CI.
compinit -D -i
source "$COMPLETION_SCRIPT"
compadd() {
    local -a matches
    if (( ${argv[(I)-[AOD]]} )); then
        builtin compadd "$@"
    else
        builtin compadd -A matches "$@"
        if (( ${#matches} )); then
            print -rl -- "${matches[@]}" >> "$COMPLETION_OUTPUT"
        fi
        builtin compadd "$@"
    fi
}
completion_probe() {
    BUFFER=$COMPLETION_LINE
    CURSOR=${#BUFFER}
    zle list-choices
    print -r -- __completion_done__ >> "$COMPLETION_OUTPUT"
    BUFFER=
}
zle -N completion_probe
bindkey "^X" completion_probe
print -r -- __completion_ready__ >> "$COMPLETION_OUTPUT"
`
