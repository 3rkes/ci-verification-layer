# P1 repository binding worksheet

All inputs are synthetic. One repository is in scope. Both captures use the
same slug, January window, job count and duration. The first capture belongs
to a different repository. The second belongs to the repository in scope.

## Independent expectations

The first capture is outside the singleton scope, so reject it even though
its dates and values agree. The second is inside that scope, so accept it.
Only the decision is displayed for each capture, in input order.

## Offline reproduction

Run this in a POSIX shell with Node.js installed. Expected stdout is two
lines, `reject` then `accept`.

```sh
node <<'JS'
const scope = { slug: "synthetic/example", repositoryId: 7001 };
const common = {
  slug: scope.slug, start: "2000-01-01", end: "2000-01-31",
  jobs: 2, durationMs: 1000
};
const captures = [
  { ...common, repositoryId: 7002 },
  { ...common, repositoryId: 7001 }
];
for (const capture of captures) {
  const bound = capture.repositoryId === scope.repositoryId;
  console.log(bound ? "accept" : "reject");
}
JS
```
