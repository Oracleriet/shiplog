# Agent Guidance — shiplog

## Project

Go CLI that generates Markdown release notes from merged GitHub pull requests.
Module: `github.com/Oracleriet/shiplog`
Go: 1.23+

## Layout

```
cmd/         CLI entry points (cobra commands)
internal/    private packages (gh client, renderer, git)
docs/        specs and design documents
specs/       feature specs (spec.md per feature)
```

## Constraints

- All GitHub API access goes through `internal/gh` — never call the API directly from cmd/.
- Output to stdout by default; file output is opt-in via `--output`.
- No config files. All behavior driven by flags.
- Exit 0 on success, exit 1 on any error. Print errors to stderr.
- No external runtime dependencies beyond Go standard library and declared go.mod deps.

## Workflow

- Tasks tracked in GitHub Project board: https://github.com/users/Oracleriet/projects/1
- Branch per task. PR to main. Squash merge.
- Run `go test ./...` before every commit.
- Use `spec` skill before implementing new features.
- Use `plan` skill to break specs into tasks.

## Style

- `gofmt` enforced. No linter exceptions without comment.
- Errors wrapped with `fmt.Errorf("context: %w", err)`.
- No `log.Fatal` outside of `main()`.
- Table-driven tests preferred.
