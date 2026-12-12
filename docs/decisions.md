# Decisions

## Made
| # | Decision | Why |
|---|---|---|
| D1 | Fail safe: any error or uncertainty runs the full suite | Trust is the product; one bad skip costs more than any savings |
| D2 | Shadow mode before any skipping | Teams must see savings and zero misses before switching selection on |
| D3 | Never run customer code; use the customer's own CI | Security, and no compute costs |
| D4 | GitHub Actions first, behind a CI adapter interface | Largest market; other CI systems follow without a rewrite |
| D5 | Launch languages: TS/JS, Python, Go | Most common in teams using AI agents heavily; JVM in Q2 |

## Open
| # | Question | Notes |
|---|---|---|
| O1 | Final stack | Proposed: Go, Python, TypeScript, Postgres, ClickHouse |
| O2 | Default confidence threshold for selection | Set from design-partner replay data |
| O3 | Open-source the CLI and plugins? | Builds trust, but competitors could reuse them |
| O4 | Cloud provider and region | One US region at launch |
| O5 | Product name | "Sieve" is a placeholder |
