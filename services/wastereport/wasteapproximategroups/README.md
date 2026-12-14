# Approximate waste report groups

This stand-alone acceptance fixture uses fictional group membership and observed CI minutes. The complete report includes Alder (17 minutes) and Birch (measured zero). Adding Cedar to the roster without an observation keeps all three rows visible. The known subtotal covers two of three groups, and the full total remains unknown.

From the repository root, reproduce the exact report comparisons offline with Go 1.23, a C compiler, and the standard library:

```sh
cd services/wastereport/wasteapproximategroups
GOTOOLCHAIN=local GOPROXY=off go test -race -count=1 -v ./...
```

The Platform area runner discovers this folder through its go.mod. The renderer and both acceptance cases live entirely in the test file.
