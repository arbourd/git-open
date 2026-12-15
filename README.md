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
$ git open [options] [path|commit|pr]
```

Run `git open` from a Git repository to open it in your browser.

```console
$ git open
$ git open main.go:42-50
$ git open 7605d91
$ git open --pr 212
$ git open --issue 212
$ git open -n --path main.go
https://github.com/arbourd/git-open/tree/main/main.go
```

### Options

| Option                         | Description                                             |
| ------------------------------ | ------------------------------------------------------- |
| `--path <path>`                | Open a file or folder. Add `:line` or `:start-end`.     |
| `--commit <sha>`               | Open a commit by hash.                                  |
| `--pr <number>` (`--mr` alias) | Open a pull request by number.                          |
| `--issue <number>`             | Open an issue by number.                                |
| `-r`, `--ref <ref>`            | Choose a branch, tag, or commit for a file or tree.     |
| `-R`, `--remote <name>`        | Use a named remote.                                     |
| `-n`, `--no-browser`           | Print the URL without opening a browser.                |
| `-h`, `--help`                 | Show usage.                                             |
| `-v`, `--version`              | Show the version.                                       |
| `--`                           | End option parsing, as in `git open -- -odd-file-name`. |

### Providers

#### Built-in providers

These hosts work without extra configuration.

| Provider  | URL                     | Commit prefix | Path prefix | Line format   | Pull request prefix | Issue prefix |
| --------- | ----------------------- | ------------- | ----------- | ------------- | ------------------- | ------------ |
| GitHub    | `https://github.com`    | `commit`      | `tree`      | `L%l-L%l`     | `pull`              | `issues`     |
| GitLab    | `https://gitlab.com`    | `-/commit`    | `-/tree`    | `L%l-%l`      | `-/merge_requests`  | `-/issues`   |
| Bitbucket | `https://bitbucket.org` | `commits`     | `src`       | `lines-%l:%l` | `pull-requests`     | `issues`     |
| Codeberg  | `https://codeberg.org`  | `commit`      | `tree`      | `L%l-L%l`     | `pulls`             | `issues`     |

#### Custom providers

To use another host, add an `open` section to your Git configuration.
Use an HTTP or HTTPS base URL with a host. Set both `commitprefix` and `pathprefix`.

```ini
[open "https://git.mydomain.dev"]
    commitprefix = commit
    pathprefix = tree
    prprefix = pulls
    issueprefix = issues
    lineformat = L%l-L%l
```

| Setting        | Value in this example | Resulting URL                                       |
| -------------- | --------------------- | --------------------------------------------------- |
| `commitprefix` | `commit`              | `https://git.mydomain.dev/<repo>/commit/<sha>`      |
| `pathprefix`   | `tree`                | `https://git.mydomain.dev/<repo>/tree/<ref>/<path>` |
| `prprefix`     | `pulls`               | `https://git.mydomain.dev/<repo>/pulls/<number>`    |
| `issueprefix`  | `issues`              | `https://git.mydomain.dev/<repo>/issues/<number>`   |

Set `prprefix` or `issueprefix` to enable the corresponding target. If its prefix is missing, that target returns an error. The provider still supports paths and commits, and the missing prefix produces no warning when the provider loads.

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
$ git config --global open.https://git.mydomain.dev.prprefix pulls
$ git config --global open.https://git.mydomain.dev.issueprefix issues
$ git config --global open.https://git.mydomain.dev.lineformat "L%l-L%l"
```

## Agent skill

An [agent skill](skills/git-open/SKILL.md) is available for AI coding agents.
