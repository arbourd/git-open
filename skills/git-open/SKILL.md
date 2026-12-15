---
name: git-open
description: Get a link or permalink to a Git repository, file, folder, line, commit, pull request, merge request, or issue. Open those pages in a browser on request.
---

# git-open

## Rules

1. To get a link, use `-n` and return the printed URL verbatim. Launch the browser only when the user explicitly asks and the workspace permits it.
2. Use `--path <path>` for files or folders and `--commit <sha>` for commit pages. Use at most one target. Omit the target and `-r` for the repository root.
3. Run inside the repo or use `git -C <dir> open`. Use `-R <name>` to select a remote.
4. Use `--pr <number>` for pull requests and `--issue <number>` for issues. `--mr` is an alias for `--pr`. Pass digits with no leading zero. Omit `-r` for pull requests and issues.

## Recipes

```sh
git open -n --path main.go:42
# https://github.com/owner/repo/tree/feature-x/main.go#L42
```

```sh
git open -n --path main.go:42-50
git open -n --commit 7605d91
git open -n --pr 212
git open -n --issue 212
git open -n --path README.md -r main
git open -n --path main.go -R fork
```

A permalink points to a fixed revision. For a file at a commit, use `--path <file> -r <sha>`.

```sh
git open -n --path main.go:42 -r "$(git rev-parse HEAD)"
# https://github.com/owner/repo/tree/<full-sha>/main.go#L42
```

## Caveats

- `-r` uses the ref as written. Without `-r`, file and folder URLs use the current branch or the full hash if HEAD is detached.
- Unpushed refs and paths missing on the remote can return a 404. Line numbers refer to the pushed file.
- A bare number of one to six digits without a leading zero can select a pull request. A bare commit hash can select a commit. Git Open infers either target only when the filesystem reports that the path does not exist. Use `--path` to select a path explicitly.
- A path outside the repo, or `.` at its root, gives the tree URL for the ref.
- The tool ignores line numbers for local directories. If a literal name such as `main.go:42` exists, the tool uses that name.
- Pass 7 to 64 lowercase hexadecimal characters to `--commit`. To get the hash for `HEAD`, use `git rev-parse HEAD`.
- The tool prints `error: <message>` and exits 1 on errors. `exit status 128` can mean no default remote or no commits for a path URL without `-r`.

## Self-hosted providers

Suggest these Git configuration keys for a self-hosted provider. A provider requires `commitprefix` and `pathprefix`. The optional `lineformat` uses `%l` for a line number.

```sh
git config --global open.https://git.example.com.commitprefix commit
git config --global open.https://git.example.com.pathprefix tree
git config --global open.https://git.example.com.lineformat "L%l-L%l"
```

Set `prprefix` for pull request links. Set `issueprefix` for issue links.

## More

`git open -h` prints usage. `man git-open` opens the installed man page.
