package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/arbourd/git-open/open"
)

func TestProcessArgs(t *testing.T) {
	cases := map[string]struct {
		args        []string
		want        options
		expectedOut string
		wantErr     string
	}{
		"no argument": {
			args: []string{},
		},
		"one argument": {
			args: []string{"LICENSE"},
			want: options{arg: "LICENSE"},
		},
		"two arguments": {
			args:    []string{"LICENSE", "README.md"},
			wantErr: `too many targets: "README.md"`,
		},
		"path with equals": {
			args: []string{"--path=main.go:10"},
			want: options{arg: "main.go:10", target: open.Path},
		},
		"commit with equals": {
			args: []string{"--commit=abc1234"},
			want: options{arg: "abc1234", target: open.Commit},
		},
		"pull request": {
			args: []string{"--pr", "212"},
			want: options{arg: "212", target: open.PullRequest},
		},
		"pull request with equals": {
			args: []string{"--pr=212"},
			want: options{arg: "212", target: open.PullRequest},
		},
		"merge request": {
			args: []string{"--mr", "212"},
			want: options{arg: "212", target: open.PullRequest},
		},
		"merge request with equals": {
			args: []string{"--mr=212"},
			want: options{arg: "212", target: open.PullRequest},
		},
		"issue": {
			args: []string{"--issue", "212"},
			want: options{arg: "212", target: open.Issue},
		},
		"issue with equals": {
			args: []string{"--issue=212"},
			want: options{arg: "212", target: open.Issue},
		},
		"issue without a value after a target": {
			args:    []string{"--path", "a", "--issue"},
			wantErr: `option "--issue" requires a value`,
		},
		"issue after a merge request": {
			args:    []string{"--mr=212", "--issue=212"},
			wantErr: `too many targets: "--issue=212"`,
		},
		"pull request value is not version": {
			args:    []string{"--pr", "-v"},
			wantErr: `option "--pr" requires a value`,
		},
		"path then commit": {
			args:    []string{"--path", "a", "--commit", "abc1234"},
			wantErr: `too many targets: "--commit"`,
		},
		"path then positional": {
			args:    []string{"--path", "a", "b"},
			wantErr: `too many targets: "b"`,
		},
		"repeated path": {
			args:    []string{"--path", "a", "--path", "b"},
			wantErr: `too many targets: "--path"`,
		},
		"positional then commit with equals": {
			args:    []string{"a", "--commit=abc1234"},
			wantErr: `too many targets: "--commit=abc1234"`,
		},
		"path with ref": {
			args: []string{"--path", "a", "-r", "main"},
			want: options{arg: "a", target: open.Path, ref: "main"},
		},
		"commit and ref are passed to GetURL": {
			args: []string{"--commit", "abc1234", "-r", "main"},
			want: options{arg: "abc1234", target: open.Commit, ref: "main"},
		},
		"path with remote and no browser": {
			args: []string{"--path", "a", "-R", "fork", "-n"},
			want: options{arg: "a", target: open.Path, remote: "fork", noBrowser: true},
		},
		"path value is not version": {
			args:    []string{"--path", "-v"},
			wantErr: `option "--path" requires a value`,
		},
		"commit value is double dash before help": {
			args:    []string{"--commit", "--", "-h"},
			wantErr: `option "--commit" requires a value`,
		},
		"missing commit value takes precedence over target count": {
			args:    []string{"--path", "a", "--commit"},
			wantErr: `option "--commit" requires a value`,
		},
		"no-browser short": {
			args: []string{"-n"},
			want: options{noBrowser: true},
		},
		"no-browser long after path": {
			args: []string{"LICENSE", "--no-browser"},
			want: options{arg: "LICENSE", noBrowser: true},
		},
		"no-browser before path": {
			args: []string{"-n", "LICENSE"},
			want: options{arg: "LICENSE", noBrowser: true},
		},
		"double dash makes no-browser a path": {
			args: []string{"--", "-n"},
			want: options{arg: "-n"},
		},
		"no-browser then double dash then path": {
			args: []string{"-n", "--", "--no-browser"},
			want: options{arg: "--no-browser", noBrowser: true},
		},
		"no-browser after double dash is an extra argument": {
			args:    []string{"--", "LICENSE", "-n"},
			wantErr: `too many targets: "-n"`,
		},
		"no-browser with help": {
			args:        []string{"-n", "--help"},
			expectedOut: "Usage: git-open",
			want:        options{done: true},
		},
		"no-browser with version": {
			args:        []string{"--no-browser", "-v"},
			expectedOut: "git-open dev\n",
			want:        options{done: true},
		},
		"help": {
			args:        []string{"--help"},
			expectedOut: "Usage: git-open",
			want:        options{done: true},
		},
		"short help after path": {
			args:        []string{"LICENSE", "-h"},
			expectedOut: "Usage: git-open",
			want:        options{done: true},
		},
		"version": {
			args:        []string{"--version"},
			expectedOut: "git-open dev\n",
			want:        options{done: true},
		},
		"unknown option": {
			args:    []string{"--foo"},
			wantErr: `unknown option "--foo"`,
		},
		"unknown short option": {
			args:    []string{"-x"},
			wantErr: `unknown option "-x"`,
		},
		"double dash makes path positional": {
			args: []string{"--", "-v"},
			want: options{arg: "-v"},
		},
		"help wins over unknown option": {
			args:        []string{"--foo", "--help"},
			expectedOut: "Usage: git-open",
			want:        options{done: true},
		},
		"version wins over too many targets": {
			args:        []string{"a", "b", "-v"},
			expectedOut: "git-open dev\n",
			want:        options{done: true},
		},
		"ref short": {
			args: []string{"-r", "v1.0.0", "LICENSE"},
			want: options{arg: "LICENSE", ref: "v1.0.0"},
		},
		"ref long after path": {
			args: []string{"LICENSE", "--ref", "main"},
			want: options{arg: "LICENSE", ref: "main"},
		},
		"ref equals": {
			args: []string{"--ref=feature/x"},
			want: options{ref: "feature/x"},
		},
		"ref with no-browser": {
			args: []string{"-n", "--ref", "main"},
			want: options{ref: "main", noBrowser: true},
		},
		"ref missing value": {
			args:    []string{"--ref"},
			wantErr: `option "--ref" requires a value`,
		},
		"ref empty value": {
			args:    []string{"--ref="},
			wantErr: `option "--ref" requires a value`,
		},
		"ref value that is a flag": {
			args:    []string{"-r", "-n", "LICENSE"},
			wantErr: `option "-r" requires a value`,
		},
		"ref value that is double dash": {
			args:    []string{"-r", "--", "LICENSE"},
			wantErr: `option "-r" requires a value`,
		},
		"short remote": {
			args: []string{"-R", "fork", "LICENSE"},
			want: options{arg: "LICENSE", remote: "fork"},
		},
		"long remote after path": {
			args: []string{"LICENSE", "--remote", "fork"},
			want: options{arg: "LICENSE", remote: "fork"},
		},
		"long remote with equals": {
			args: []string{"--remote=fork"},
			want: options{remote: "fork"},
		},
		"remote with ref and no browser": {
			args: []string{"-n", "-r", "main", "-R", "fork"},
			want: options{ref: "main", remote: "fork", noBrowser: true},
		},
		"remote without value": {
			args:    []string{"-R"},
			wantErr: `option "-R" requires a value`,
		},
		"remote value is not help or version": {
			args:    []string{"-R", "-v"},
			wantErr: `option "-R" requires a value`,
		},
		"remote value is double dash before help": {
			args:    []string{"-R", "--", "-h"},
			wantErr: `option "-R" requires a value`,
		},
		"ref value is not help or version": {
			args:    []string{"-r", "-h"},
			wantErr: `option "-r" requires a value`,
		},
		"repeated remote last wins": {
			args: []string{"-R", "a", "-R", "b"},
			want: options{remote: "b"},
		},
		"double dash alone": {
			args: []string{"--"},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			opts, err := processArgs(c.args, &out)

			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("unexpected error:\n\t(GOT): %v\n\t(WNT): %q", err, c.wantErr)
				}
				if !strings.Contains(err.Error(), usage) {
					t.Fatalf("error does not include usage:\n\t(GOT): %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error:\n\t(GOT): %#v\n\t(WNT): nil", err)
			}
			if opts != c.want {
				t.Fatalf("unexpected options:\n\t(GOT): %#v\n\t(WNT): %#v", opts, c.want)
			}
			if c.expectedOut == "" && out.Len() != 0 {
				t.Fatalf("unexpected output:\n\t(GOT): %q\n\t(WNT): none", out.String())
			}
			if !strings.Contains(out.String(), c.expectedOut) {
				t.Fatalf("unexpected output:\n\t(GOT): %q\n\t(WNT): contains %q", out.String(), c.expectedOut)
			}
		})
	}
}
