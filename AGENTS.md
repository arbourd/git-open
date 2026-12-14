# AGENTS.md

## Run locally

Use `-n` whenever you run `git open`, `git-open`, or `./git-open`. Ask before testing a browser launch. Use `-h` for in-binary help because Git intercepts `git open --help`.

For Go changes, run the relevant checks.

```sh
go build .
go vet ./...
go test -race ./...
golangci-lint run ./...
govulncheck ./...
```

Run `actionlint` after changes to `.github/workflows`.

After changing `.github/renovate.json`, run `bunx --package renovate renovate-config-validator --strict`.

## Change the CLI or URL flow

Before changing argument parsing, target resolution, or providers, read [ARCHITECTURE.md](ARCHITECTURE.md). Update it when that flow changes.

- For new flags, add cases in `TestProcessArgs`. Update `usage`, [the man page](man/git-open.1), [the README](README.md), and [the agent skill](skills/git-open/SKILL.md). Update the skill whenever CLI output or behavior changes.
- Use `optionValue` for new value flags. Add each flag spelling to the first `switch` in `processArgs` so the help and version scan skips its separate value.
- Read the flag value before counting its target. Count positional targets, `--path`, and `--commit` in one place after the switch. Preserve how `parseType` resolves positional targets.
- Keep URL generation in `open/`. Use `filepath.ToSlash` for filesystem paths in URLs.
- Use `gitw` or `ldez/go-git-cmd-wrapper/v2` for Git operations outside tests. Keep the fallback from `gitw.Toplevel` to `gitw.AbsoluteGitDir` for bare repositories.
- Wrap errors with `fmt.Errorf("context: %w", err)`. For an unknown remote, return the error that names the remote and omit Git's `exit status 2`. Keep remote URLs out of errors because they can contain credentials.

## Change providers or tests

- Use Git configuration for user-specific providers. See [Providers in the README](README.md#providers).
- For a new default provider, add cases in `TestCommitURL`, `TestPathURL`, `TestLineAnchor`, `TestRootURL`, and `TestDefaultProvidersLineFormat`.
- Add new remote formats to `TestParseRepository`. If you move `open/`, update the checkout paths in `TestParsePath`.
- Use `runGit` in test repos to disable commit signing. In tests that load provider configuration, set `GIT_CONFIG_GLOBAL` to a temporary file.
