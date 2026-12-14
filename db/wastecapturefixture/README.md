# Synthetic waste capture storage fixture

From this directory, run `go test -race -count=1 -json ./...` with Go 1.23.
The repository Platform script discovers this module under `db`.

The JSON files model standalone report captures for a synthetic repository over
a half-open UTC window. Callers supply the expected repository, window, capture
identifier and mode on each read and write. A full total requires explicit
window exhaustion and a complete capture. The observed run count survives partial
coverage. Measured minutes, including zero, retain a null estimate when pricing evidence is absent.
