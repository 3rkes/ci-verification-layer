# Synthetic waste report file publication

The Linux test package `ci-verification-layer/cli/wastefilefixture` uses Go 1.23 language semantics and only the standard library. Each subtest creates a private temporary directory. The input is two fixed lines of synthetic text. Exact byte comparisons preserve the literal unknown value, numeric zero and final newline. These bytes are independent of any report schema.

The fixture stages bytes in the destination directory. After the first line, every case reads the destination to verify that it still contains the entire previous report or is still absent. The simulated write failure returns an error after writing that prefix. The cancellation case cancels the context at the same point and returns normally from the renderer. The two success cases finish writing the second line. Every case checks the final destination and enumerates the directory for leftover staging files.

## Publication boundary

A successful same-directory rename is the linearization point. On a Linux filesystem supporting atomic replacement, a lookup of the destination sees the old binding (or absence) before the rename and the complete new file afterward. An already open reader can keep reading the old inode. Rendering and closing the staged file must succeed, and the final context check must pass before rename. Cancellation racing after that check can lose to publication. Staging in the destination directory keeps both paths on the same filesystem. Cross-filesystem copying would lose the single rename boundary.

Coverage is limited to a private directory on a local Linux filesystem with ordinary cleanup permissions. The test has a Linux build constraint. Windows, network filesystems, concurrent writers and cleanup failures are outside the verified scope. A crash can leave staged files behind. Crash or power-loss durability would require additional synchronization.

## Offline reproduction

From the repository root with a local Go toolchain on PATH:

```sh
cd cli/wastefilefixture
env GOENV=off GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -mod=readonly -count=1 -v ./...
```

Synthetic local result on linux/amd64 with Go 1.27.5: all six subtests passed (existing and absent output, each with success, cancellation and simulated write error). Go 1.23 toolchain execution, hosted CI discovery and production CLI integration remain unverified.
