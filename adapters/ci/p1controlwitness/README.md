# P1 target and control identity witness

This offline fixture checks whether two invented observations belong to their independently assigned repositories. Its envelope is local to this folder. `witness.mjs` holds the issued assignments. The caller supplies only observations, so changing an observation cannot change an assignment.

Both observations have a total of 17. The target must carry the exact opaque ID `r_A09` and the control must carry `r_a09`. The exact pair passes in either record order. Exchanging just the IDs preserves both totals and both distinct IDs, but fails the role check. Reusing one ID for both roles also fails. The fixture checks the whole envelope before recording either fake dispatch. The dispatch list exists only in memory.

`expectations.mjs` contains literal inputs and outcomes and imports no fixture logic. From the repository root with Node.js 22, run the owning suite:

```sh
cd adapters/ci/p1controlwitness && npm test
```

Scope and design context: [issue #685](https://github.com/3rkes/ci-verification-layer/issues/685), [acquisition design #667](https://github.com/3rkes/ci-verification-layer/pull/667), and [pinned project decisions](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/docs/decisions.md).
