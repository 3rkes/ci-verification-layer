# Equivalent retry command profile

This offline Go fixture holds the fictional test ID and revision fixed. The command strings are data. The first attempt fails with coverage enabled after 17 seconds. A fresh 23-second pass with coverage disabled brings observed work to 40 seconds. A cached pass with coverage enabled contributes no execution time or recovery evidence.

A fresh 19-second pass with the original command brings observed work to 59 seconds. A separate synthetic classification of the original failure supports attributing its 17 seconds to flakes. Without that classification, attributed time remains zero.

Run from the repository root with Go 1.23:

```sh
(cd services/selection && go test -count=1 -v -run '^TestEquivalentRetryCommandProfile$' ./wastecommandcontext)
```
