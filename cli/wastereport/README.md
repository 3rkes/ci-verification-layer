# Synthetic waste-report input check

From the repository root, run the local command with Go 1.20 or later.

```sh
cd cli/wastereport
printf '%s\n' 'synthetic-actions-v1 CCCCCCCCCCCCCCCCCCCCCCCCCCCCCC' | go run . --fixture
go test -count=1 ./...
```

The command accepts one ASCII line on standard input. After the literal prefix and one space, provide exactly 30 day markers in chronological order followed by one LF and EOF. Each marker describes the synthetic provider's evidence coverage for that day. C means complete, P means partially observed, and ? means unknown. The parser reads at most one byte beyond the fixed record length.

All C yields `synthetic evidence: complete` and exit 0. Any observed evidence mixed with missing or partial coverage yields `partial` and exit 1. All unknown days, malformed records and read errors yield `unavailable` and exit 1. The compiled binary exits 2 for invalid arguments and 124 when its three-second process deadline expires. Go's launcher can map a child's nonzero exit to 1. Use `go build -o wastereport .` to inspect the binary's exit codes directly.

The process tests exercise the local entry point and a stalled input stream. Coverage labels are fixture declarations. Production collection, pagination, identity, report accounting and rendering, billing, savings and the 15-minute report target remain unverified. The 30-marker format and injected io.Reader snapshot source are private synthetic inputs. Issue #283 proposes a separate production contract awaiting review.
