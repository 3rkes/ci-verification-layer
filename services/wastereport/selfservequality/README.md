# Synthetic evidence coverage

From the repository root, run the fixed offline report and its checks with Go 1.23. The module uses only the standard library.

```sh
cd services/wastereport/selfservequality
GOPROXY=off GOTOOLCHAIN=local go run .
GOPROXY=off GOTOOLCHAIN=local go test -count=1 -v ./...
```

The report reads the committed normalized job-start transcript and the partial listing in the created-window gap fixture. It counts distinct repo/run/attempt triples and repo/run/attempt/job identities with observed starts in the half-open UTC window. Equal deliveries count once. A retry counts separately. Run counts cover only attempts with attributable job starts. A missing or invalid UTC start on a potentially executed job in this repository leaves window membership unknown until a valid start for the same job identity resolves it. The report retains independently observed attempts and marks an otherwise complete traversal partial with reason `unknown_start`. A complete traversal with resolved membership supplies the fixture window denominator. A partial traversal supplies observed counts and a null denominator.

The complete fixture has four jobs across two attempts. A missing end and a reversed interval leave two durations unknown. Both attempts lack linked test events and author evidence. Those two gap counters describe evidence absent from these fixed history-only inputs. They do not establish how many tests executed or who authored the changes. The truncated listing returns zero observed jobs despite an older synthetic parent with a job starting inside the window.

The report groups deliveries by repository, run, attempt and job before applying the window. Contradictory starts that could place a job in the window leave membership unresolved. Compatible deliveries can supply a missing start in either order. The tests exercise those counts, measured zero, and an exhaustive empty listing. This fixture reader assumes normalized contract pages in transcript order. Live traversal, reconciliation of arbitrary provider data, test-event linkage and PR author attribution are outside its scope. It produces no billing, waste or savings estimates. Production coverage and performance remain unverified. Issue #44 gates shadow use and selection savings.
