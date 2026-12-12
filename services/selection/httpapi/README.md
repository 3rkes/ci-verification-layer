# Selection HTTP boundary

Mount NewHandler with an injected Selector for POST requests. The package uses
the enclosing selection Go module. From services/selection run
`go test -race ./httpapi`. The selection workflow discovers that module and
runs its packages with `go vet ./...` and `go test -race ./...`.

The handler accepts one selection.v1 object up to 1 MiB. A complete, valid
binding allows a typed full-suite fallback. Unreadable, oversized, ambiguous
or unbound input (including an unsupported version) can yield HTTP 400. On
any HTTP error, incomplete response or deadline the caller runs its normal
full job. The caller starts its own three-second deadline before preparation.

Selector implementations supply the applicable repository cutoff, honor
context cancellation and persist skip reasons under the decision ID before
returning a subset. Fixtures exercise this boundary in process. Persistence,
real selector behavior, transport and deployment require separate integration.
