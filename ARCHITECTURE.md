# ARCHITECTURE.md

`git-open` turns a local Git target into a URL. It prints the URL with `-n` or hands it to the system browser opener. For the full command reference, see [README.md](README.md) and [man/git-open.1](man/git-open.1).

## Project structure

| Path | Responsibility |
| --- | --- |
| [main.go](main.go) | Parses arguments and handles terminal output and browser launch. |
| [open/open.go](open/open.go) | Resolves the target and selects the provider. |
| [open/provider.go](open/provider.go) | Loads provider definitions and builds URLs. |
| [gitw](gitw) | Runs local Git commands and reads their results. |

## Command flow

`processArgs` passes the target text, target type, ref, and remote name to `GetURL`. `GetURL` resolves the target against the local repository and asks the matching provider to build the URL. The CLI prints the URL or passes it to `InBrowser`. The browser opener accepts HTTP and HTTPS URLs with a host name.

### Target selection

`GetURL` starts from the working tree root or the Git directory in a bare repository. The CLI distinguishes the repository root, paths, commits, pull requests, and issues. An existing path takes priority over a positional argument that resembles a commit hash or pull request number.

For a path, an explicit ref selects the tree. Otherwise, the resolver uses the current branch or the commit at a detached HEAD.

### Path resolution

1. `parsePath` gives an existing literal name priority over a trailing `:line` or `:start-end`. If the literal name is unavailable on disk, `parsePath` separates a recognized suffix. It drops line numbers for directories.
2. It resolves symbolic links in the existing part of the path. An empty path, the repository root, or a path that resolves outside the repository selects the tree at the ref.
3. Otherwise, the URL keeps the repository-relative path. This includes missing paths, which can exist at another ref.

## External integrations

`gitw.RemoteURL` reads the remote named by `--remote` or uses Git's default. `parseRepository` extracts the host and repository path from URL and SCP-style remotes. URL generation stops for remotes with no host.

`GetURL` takes the first exact host match. It checks built-in providers for GitHub, GitLab, Bitbucket, and Codeberg before custom providers from `git config`. Each provider builds a URL from its base URL and the repository path. For `PullRequest` and `Issue`, `GetURL` calls `PullRequestURL` or `IssueURL`. These methods append the target prefix and number, or return an error if the prefix is missing. If the provider supports single lines only, a range links to its first line.

URL construction uses local Git data. When the CLI opens the URL, the browser makes the web request.

### Credentials

Generated URLs omit credentials from the Git remote. If the remote URL is malformed, the error omits the entire input URL.

## Testing

[main_test.go](main_test.go) covers argument parsing and target conflicts. [open/open_test.go](open/open_test.go) uses temporary Git repositories for cases such as a commit hash that also names a file. [open/provider_test.go](open/provider_test.go) covers URL formats and custom provider configuration. [gitw/gitw_test.go](gitw/gitw_test.go) covers Git lookups.
