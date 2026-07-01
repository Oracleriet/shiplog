# shiplog — Initial Spec

## What

`shiplog` is a Go CLI that generates clean Markdown release notes from merged GitHub pull requests between two git tags.
It detects the current repository from the local git remote, queries the GitHub API for PRs whose commits fall between the two refs, groups them by label, and prints the result to stdout or writes it to a file.

## Context

Release notes are typically assembled by hand from PRs, which is slow and error-prone.
`shiplog` automates this by treating merged PRs as the authoritative record of what changed.
The repo is empty today (`go.mod`, `README.md`, `LICENSE`, `AGENTS.md`).
No existing code patterns to match — this spec establishes them.

## Requirements

1. Accept exactly two positional arguments: `<prev-tag>` and `<new-tag>`.
2. Detect the GitHub owner/repo from the local git remote (`origin`) by default.
3. Accept `--repo owner/repo` to override the detected repo.
4. Accept `--output <file>` to write Markdown to a file; default is stdout.
5. Accept `--token <token>` to supply a GitHub API token; fall back to `GITHUB_TOKEN` env var, then to `gh` CLI auth.
6. Find all merged PRs whose merge commit appears in `git compare <prev-tag>...<new-tag>`.
7. Group PRs by label. PRs with multiple labels use the first label. PRs with no label go under **Other**.
8. Print Markdown with one `##` section per label group, PRs as list items: `- #<n> <title> (@<author>)`.
9. Exit 0 on success. Exit 1 on any error; print the error to stderr.
10. Print nothing to stderr on success (stdout only).

## Design

### Components

```
cmd/
  root.go        cobra root command, flag definitions, wires together internals
internal/
  git/
    remote.go    detect GitHub owner/repo from git remote URL
  gh/
    client.go    GitHub API client wrapper (auth, rate limit handling)
    compare.go   fetch commits between two refs via compare API
    pulls.go     fetch PRs for a commit SHA; deduplicate by PR number
  render/
    markdown.go  group PRs by label, render Markdown string
main.go          cobra Execute()
```

### Data Flow

```
args: prev-tag, new-tag
      │
      ▼
git/remote.go ──► owner, repo
      │
      ▼
gh/compare.go ──► []commitSHA  (GitHub compare API)
      │
      ▼
gh/pulls.go ────► []PR         (per-commit, deduplicated)
      │
      ▼
render/markdown.go ► string
      │
      ▼
stdout or --output file
```

### Key Interfaces

```go
// internal/gh
type PR struct {
    Number int
    Title  string
    Author string
    Labels []string
    URL    string
}

func CompareCommits(ctx context.Context, client *github.Client, owner, repo, base, head string) ([]string, error)
func PRsForCommit(ctx context.Context, client *github.Client, owner, repo, sha string) ([]PR, error)

// internal/render
func Markdown(prs []PR) string
```

### Auth Resolution

`go-gh` (`github.com/cli/go-gh/v2`) resolves auth in order:
1. `--token` flag
2. `GITHUB_TOKEN` env var
3. `gh` CLI token store (`~/.config/gh/hosts.yml`)

This means users with `gh` installed need no extra setup.

### PR Discovery

Use GitHub's compare API (`GET /repos/{owner}/{repo}/compare/{base}...{head}`) to get commit SHAs.
For each SHA, call `GET /repos/{owner}/{repo}/commits/{sha}/pulls` to find associated PRs.
Deduplicate by PR number.
This is N+1 API calls but is accurate — no date-based approximation.

### Markdown Output Format

```markdown
## Bug Fixes

- #42 Fix token expiry check (@alice)
- #38 Handle empty response body (@bob)

## Features

- #45 Add --output flag (@alice)

## Other

- #41 Update dependencies (@dependabot)
```

## Decisions

### D1: PR discovery via compare API + per-commit PR lookup

**Choice:** compare API → commit SHAs → `GET /commits/{sha}/pulls` per SHA.
**Alternatives:**
- Search API with merged date range — fast but approximate; tag dates don't map cleanly to merge windows.
- GraphQL — fewer round-trips but adds query complexity early.

**Why:** Exact commit-based lookup is correct by definition.
Reversible: yes, switching to GraphQL later is a drop-in change inside `gh/`.

### D2: CLI framework — cobra

**Choice:** `github.com/spf13/cobra` v1.10.2.
**Alternatives:** stdlib `flag` — simpler but no subcommand support and weaker help generation.
**Why:** Standard in Go CLIs; allows future subcommands without rewrite. Reversible: yes.

### D3: GitHub client — go-github + go-gh for auth

**Choice:** `github.com/google/go-github/v68` for API calls; `github.com/cli/go-gh/v2` for auth token resolution only.
**Alternatives:** Raw `net/http` — more control but reimplements pagination and auth.
**Why:** go-github covers the exact endpoints needed. go-gh auth integration means zero setup for users already using `gh`.
Reversible: yes.

### D4: Label grouping — first label wins

**Choice:** When a PR has multiple labels, use the first label as its group.
**Alternatives:** Duplicate PR under each label (verbose); configurable priority list (over-engineered for v1).
**Why:** Simple, deterministic, easy to reason about. Reversible: yes.

`Assumption:` Label order from the GitHub API is insertion order — this is consistent in practice.

### D5: PRs with no label → "Other"

**Choice:** Ungrouped PRs appear under a hard-coded `## Other` section at the end.
**Alternatives:** Omit unlabelled PRs (loses visibility); configurable fallback name (unnecessary for v1).
**Why:** Nothing should silently disappear from release notes. Reversible: yes.

## Versions

| Dependency | Version | Source |
|---|---|---|
| Go | 1.23 | `go.mod` |
| `github.com/spf13/cobra` | v1.10.2 | proxy.golang.org |
| `github.com/google/go-github/v68` | v68.0.0 | proxy.golang.org |
| `github.com/cli/go-gh/v2` | v2.13.0 | proxy.golang.org |

## Invariants

- Two runs with the same inputs and repo state produce identical output.
- No PR is silently dropped — unlabelled PRs appear under Other.
- `--output` and stdout are mutually exclusive; writing to a file never prints to stdout.
- Exit code is always 0 or 1. Never panic in production paths.

Check with: `go test ./...` and the golden-file tests in `internal/render`.

## Error Behavior

| Condition | Exit | Message (stderr) |
|---|---|---|
| `origin` remote not found or not GitHub | 1 | `could not detect GitHub repo from git remote: <detail>` |
| `--repo` format invalid (not `owner/repo`) | 1 | `--repo must be in owner/repo format` |
| Tag not found (GitHub 404) | 1 | `tag "<tag>" not found in <owner>/<repo>` |
| No auth resolved | 1 | `no GitHub token found; set GITHUB_TOKEN or run "gh auth login"` |
| GitHub rate limit hit | 1 | `GitHub API rate limit exceeded; reset at <time>` |
| No PRs found between tags | 0 | *(empty Markdown output; no stderr)* |
| File write error (`--output`) | 1 | `could not write to <file>: <detail>` |

Errors are wrapped: `fmt.Errorf("context: %w", err)`. No `log.Fatal` outside `main()`.

## Testing Strategy

- **Unit — `internal/render`:** golden-file tests. Feed a fixed `[]PR` slice, assert exact Markdown output.
- **Unit — `internal/git`:** table-driven tests for remote URL parsing (HTTPS and SSH variants, edge cases).
- **Unit — `internal/gh`:** mock HTTP server returning fixture JSON; assert correct PR deduplication.
- **Integration:** skipped in CI unless `GITHUB_TOKEN` is set. One real API call against a known public repo with known tags.
- **CLI smoke test:** `go run . --help` exits 0.

Run with `go test ./...`.

## Out of Scope

- Filtering PRs by author, milestone, or custom label priority.
- Subcommands (single command only in v1).
- Configuration files.
- GitHub Enterprise.
- Changelog file management (append, version headers).
- AI-generated summaries per PR or per section.
