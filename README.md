# git-open

`git open` opens the Git repository in your browser.

## Installation

Install with Homebrew.

```console
$ brew install arbourd/tap/git-open
```

Or install with Go.

```console
$ go install github.com/arbourd/git-open@latest
```

## Usage

```console
$ git open [options] [path|commit]
```

Use paths, commit hashes, refs, and remote names from your repository.

```console
# Open the repository root
$ git open

# Open a file or folder
$ git open main.go

# Open a line or range of lines
$ git open main.go:42
$ git open main.go:42-50

# Open a commit
$ git open 7605d91

# Open a file or commit by flag
$ git open --path main.go
$ git open --commit 7605d91

# Use a named remote
$ git open main.go -R fork

# Open a repository in another directory
$ git -C ~/src/my-repo open
```

### Options

Accepts one optional target.

| Option                  | Description                                             |
| ----------------------- | ------------------------------------------------------- |
| `--path <path>`         | Open a file or folder (accepts `:line` or `:start-end`) |
| `--commit <sha>`        | Open a commit by hash (7 to 64 lowercase hex digits)    |
| `-r`, `--ref <ref>`     | Open at a branch, tag, or commit                        |
| `-R`, `--remote <name>` | Use the named remote instead of the default             |
| `-n`, `--no-browser`    | Print the URL instead of opening the browser            |
| `-h`, `--help`          | Show usage                                              |
| `-v`, `--version`       | Show the version                                        |
| `--`                    | End option parsing                                      |

`--no-browser` prints only the URL to standard output. These examples use the
GitHub remote for git-open and the `main` branch.

```console
$ git open --path main.go -n
https://github.com/arbourd/git-open/tree/main/main.go
$ git open --no-browser --commit 7605d91
https://github.com/arbourd/git-open/commit/7605d91
```

Use `--ref` with a path or on its own. A commit target cannot be combined with `--ref`.

```console
$ git open --path main.go --ref 7605d91
$ git open --ref v1.0.0
```

`--remote=<name>` also works. An unknown remote is an error.

```console
$ git open main.go --remote fork
$ git open --ref v1.0.0 --remote upstream
```

Use `--` to open a path that starts with a dash.

```console
$ git open -- -odd-file-name
```

### Providers

#### Built-in providers

These hosts work without extra configuration.

| Provider  | URL                     | Commit prefix | Path prefix | Line format   |
| --------- | ----------------------- | ------------- | ----------- | ------------- |
| GitHub    | `https://github.com`    | `commit`      | `tree`      | `L%l-L%l`     |
| GitLab    | `https://gitlab.com`    | `-/commit`    | `-/tree`    | `L%l-%l`      |
| Bitbucket | `https://bitbucket.org` | `commits`     | `src`       | `lines-%l:%l` |
| Codeberg  | `https://codeberg.org`  | `commit`      | `tree`      | `L%l-L%l`     |

#### Custom providers

To use another host, add an `open` section to your Git configuration.
Use an HTTP or HTTPS base URL with a host. Set both `commitprefix` and `pathprefix`.

```ini
[open "https://git.mydomain.dev"]
    commitprefix = commit
    pathprefix = tree
    lineformat = L%l-L%l
```

| Setting | Value in this example | Resulting URL |
| --- | --- | --- |
| `commitprefix` | `commit` | `https://git.mydomain.dev/<repo>/commit/<sha>` |
| `pathprefix` | `tree` | `https://git.mydomain.dev/<repo>/tree/<ref>/<path>` |

Set `lineformat` if your provider can link to lines in a file. With `L%l-L%l`,
git-open adds these suffixes to the file URL.

```text
main.go:42     → #L42
main.go:42-50  → #L42-L50
```

Each `%l` stands for a line number. Use one `%l` for single lines or two for
the start and end of a range.

If you leave out `lineformat` or supply an invalid format, git-open warns and
still builds the file URL without a line link. More than two `%l` placeholders
or a placeholder such as `%v` makes the format invalid.

You can also add the same example to your global Git configuration with these commands.

```console
$ git config --global open.https://git.mydomain.dev.commitprefix commit
$ git config --global open.https://git.mydomain.dev.pathprefix tree
$ git config --global open.https://git.mydomain.dev.lineformat "L%l-L%l"
```

## Agent skill

An [agent skill](skills/git-open/SKILL.md) is available for AI coding agents.
