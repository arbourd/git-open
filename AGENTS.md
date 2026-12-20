# AGENTS.md

## Change behavior

- Before changing argument parsing, target resolution, or providers, read [ARCHITECTURE.md](ARCHITECTURE.md). Update it if the command flow changes.
- For a new value flag, use `optionValue` and add every spelling to the help and version scan in `processArgs`. Read the value before counting the target. Keep target counting in one place and preserve how `parseType` resolves positional targets.
- Keep URL generation in `open/`. Use `filepath.ToSlash` for paths in URLs. Use `gitw` or `ldez/go-git-cmd-wrapper/v2` for Git operations outside tests. Preserve the bare repository fallback from `gitw.Toplevel` to `gitw.AbsoluteGitDir`.
- Wrap errors with `fmt.Errorf("context: %w", err)`. For an unknown remote, name the remote and omit Git's `exit status 2`. Keep remote URLs out of errors because they can contain credentials.
- For user-specific providers, use [Git configuration](README.md#custom-providers).

## Test locally

- Pass `-n` when resolving a URL. Ask before testing a browser launch.
- Cover new flags in `TestProcessArgs`. Cover a new default provider in the commit, path, line anchor, root, pull request, issue, and line format tests in [open/provider_test.go](open/provider_test.go). Cover new remote formats in `TestParseRepository`. If you move `open/`, update the checkout paths in `TestParsePath`.
- Use `runGit` in test repositories to disable commit signing. Set `GIT_CONFIG_GLOBAL` to a temporary file when tests load provider configuration.

## Update CLI documentation

- For user-facing CLI changes, update the affected `usage` text in `main.go`, [man page](man/git-open.1), [README](README.md), and [bundled skill](skills/git-open/SKILL.md).

## Validate changes

For GoReleaser changes, run `goreleaser check`. If archive contents change, use a local snapshot to make sure the archive includes the agent skill under `skills/`.

For Go changes, run these checks before reporting completion. Build into a temporary directory because the checkout contains a tracked executable.

```sh
git_open_build_dir="$(mktemp -d "${TMPDIR:-/tmp}/git-open-build.XXXXXX")"
go build -o "$git_open_build_dir/git-open" .
go vet ./...
go test -race ./...
golangci-lint run ./...
govulncheck ./...
```

Report failures or skipped checks.

- For workflow changes, run `actionlint`.
- For changes to `.github/renovate.json`, run `bunx --package renovate renovate-config-validator --strict`.

## GitHub Release

Use the installed `github-release` skill. Agents must never push tags or publish releases.

Include commits that change the `git-open` command, flags, behavior, or output, or the installed files under `completions/`, `man/`, and `skills/`. Skip commits that change only tests, `README.md`, `AGENTS.md`, `ARCHITECTURE.md`, `.agents/`, `.github/`, or Go module and Renovate updates that do not change behavior.
