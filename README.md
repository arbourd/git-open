# git-open

`git open` opens the Git repository in your browser.

## Installation

Requires Git 2.13 or newer.

Install with Homebrew.

```sh
brew install arbourd/tap/git-open
```

Or install with Go.

```sh
go install github.com/arbourd/git-open@latest
```

### Shell completions

The [release archives](https://github.com/arbourd/git-open/releases) include completion scripts in `completions/`. Keep the scripts in a permanent directory and use absolute paths in shell startup files.

- Bash (4+): Source `completions/git-open.bash` from `~/.bashrc`. Load Git's Bash completion first if you use `git open`.
- Zsh: Source `completions/git-open.zsh` from `~/.zshrc` after `compinit`.
- Fish: Copy `completions/git-open.fish` to `$XDG_CONFIG_HOME/fish/completions/` (default: `~/.config/fish/completions/`).

Completion includes files, branches, tags, and remote names.

Fish’s Git completer drops `-C <dir>` before it calls the `git-open` completer. For Fish file, ref, and remote completion, change to that directory and use `git open`. See [Fish issue #13159](https://github.com/fish-shell/fish-shell/issues/13159).

## Usage

Run these commands from a Git repository.

### Open the repository

```sh
git open
```

### Open the upstream repository

From a fork with a remote named `upstream`, run the following command.

```sh
git open --remote upstream
```

### Open a file or commit

```sh
git open main.go:42-50
git open --commit 7605d91
```

### Open a pull request or issue

```sh
git open --pr 212
git open --issue 212
```

### Print a URL

```sh
git open --no-browser --path main.go
```

### Use a custom provider

GitHub, GitLab, Bitbucket, and Codeberg work without extra configuration.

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

The optional `prprefix` and `issueprefix` keys enable pull request and issue links.
Set `lineformat` for links to file lines. In this example, `main.go:42-50` adds `#L42-L50` to the URL.

## Documentation

Run `git open -h` for usage. If you installed the man page, run `git open --help` to read it.
See [ARCHITECTURE.md](ARCHITECTURE.md) for an overview of the code.

## Agent skill

See the [`git-open` agent skill](skills/git-open/SKILL.md).

## License

[MIT License](LICENSE)
