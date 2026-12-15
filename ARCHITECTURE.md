# ARCHITECTURE.md

`git-open` turns a local Git target into a URL. It prints the URL with `-n` or hands it to the system browser opener. For the full command reference, see [README.md](README.md) and [man/git-open.1](man/git-open.1).

## Project structure

| Path | Responsibility |
| --- | --- |
| [main.go](main.go) | Parses arguments and handles terminal output and browser launch. |
| [open/open.go](open/open.go) | Resolves the target and selects the provider. |
| [open/provider.go](open/provider.go) | Loads provider definitions and builds URLs. |
| [gitw](gitw) | Runs local Git commands and reads their results. |

## From arguments to a URL

`processArgs` passes the target text, target type, ref, and remote name to `GetURL`. `GetURL` resolves the target against the local repository and asks the matching provider to build the URL. The CLI then prints or opens it. `InBrowser` requires an HTTP or HTTPS URL with a host name before it starts the opener.

### Argument parsing

The first pass handles help and version before ordinary validation. It stops at `--` and skips flag values so a value such as `-v` cannot trigger version output.

The second pass treats everything after `--` as positional. It counts the positional argument, `--path`, and `--commit` as targets and accepts at most one. It reads a flag's value before counting the target, so a missing value takes precedence over a second target.

### Target selection

`GetURL` starts at the working tree root. The Git directory serves as the fallback because a bare repository has no working tree.

```mermaid
flowchart TD
    Input{"How was the target supplied?"}
    Input -->|"--path"| Path["Path"]
    Input -->|"--commit"| Valid{"7 to 64 lowercase hex characters?"}
    Input -->|"Positional or omitted"| Empty{"Empty argument?"}

    Valid -->|"Yes"| Commit["Commit"]
    Valid -->|"No"| Invalid["Invalid commit"]
    Empty -->|"Yes"| Root["Root"]
    Empty -->|"No"| Hex{"7 to 64 lowercase hex characters?"}
    Hex -->|"No"| Path
    Hex -->|"Yes"| Exists{"Does the name exist on disk?"}
    Exists -->|"Yes"| Path
    Exists -->|"No"| Commit

    Root --> RootRef{"-r supplied?"}
    RootRef -->|"No"| Landing["Repository landing page"]
    RootRef -->|"Yes"| Tree["Tree at the requested ref"]

    Path --> PathRef{"-r supplied?"}
    PathRef -->|"Yes"| Requested["Resolve the path at the requested ref"]
    PathRef -->|"No"| Current["Resolve the path at the current ref"]

    Commit --> CommitRef{"-r supplied?"}
    CommitRef -->|"Yes"| Conflict["Ref and commit conflict"]
    CommitRef -->|"No"| Page["Commit page"]
```

For the positional or omitted target, `Auto` calls `parseType` to choose the type. A `Root` target with `-r` becomes `Path` with an empty path.

For a `Path` target without `-r`, `gitw.CurrentRef` reads the current branch or, if HEAD is detached, the full commit hash. To open a file as it was at a commit, use `--path <file> -r <sha>`.

### Path resolution

1. `parsePath` gives an existing literal name priority over a trailing `:line` or `:start-end`. If the literal name is unavailable on disk, `parsePath` separates a recognized suffix. It drops line numbers for directories.
2. It resolves symbolic links in the existing part of the path. An empty path, the repository root, or a path that resolves outside the repository selects the tree at the ref.
3. Otherwise, the URL keeps the repository-relative path. This includes missing paths, which can exist at another ref.

## External integrations

`gitw.RemoteURL` reads the remote named by `-R` or uses Git's default. `parseRepository` extracts the host and repository path from URL and SCP-style remotes. URL generation stops for remotes with no host.

`GetURL` takes the first exact host match. It checks built-in providers for GitHub, GitLab, Bitbucket, and Codeberg before custom providers from `git config`. Each provider builds `{BaseURL}/{repo}[/{CommitPrefix|PathPrefix}/{ref/sha}[/{path}]]`. If the provider supports single lines only, a range links to its first line. The browser makes the request to the provider.

### Credentials

Generated URLs omit credentials from the Git remote. If the remote URL is malformed, the error omits the entire input URL.

## Testing

[main_test.go](main_test.go) covers argument parsing and target conflicts. [open/open_test.go](open/open_test.go) uses temporary Git repositories for cases such as a commit hash that also names a file. [open/provider_test.go](open/provider_test.go) covers URL formats and custom provider configuration. [gitw/gitw_test.go](gitw/gitw_test.go) covers Git lookups.

## Glossary

| Term | Meaning |
| --- | --- |
| Target | The repository, path, or commit to open. |
| Ref | The branch, tag, or commit that selects a version of the tree. |
| Provider | The rules for building web URLs for a Git host. |
| `Auto` | The target type that asks `GetURL` to infer the destination. |
