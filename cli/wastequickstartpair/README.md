# Offline waste report pair

From the repository root, run the example in Bash with Node 22. The fixture
recognizes synthetic/alpha and synthetic/beta. Times use UTC with milliseconds.
The start is inclusive and the end exclusive.

```bash
cd cli/wastequickstartpair
tmp=$(mktemp -d)
node render.cjs "$tmp/reports" synthetic/alpha 2026-01-01T00:00:00.000Z 2026-02-01T00:00:00.000Z
```

On success stdout contains one absolute directory path. Open report.txt and
report.json inside that directory. Each records the invocation, repository,
interval and subtotal. To reuse the output root, run this in the same shell:

```bash
node render.cjs "$tmp/reports" synthetic/beta 2026-02-01T00:00:00.000Z 2026-03-01T00:00:00.000Z
```

Both examples total seven synthetic minutes. Each invocation allocates its own
directory, verifies both files and then prints its path. Consume stdout only
on success. Older directories remain available by their original paths.

Run `npm ci --offline && npm test` here to reproduce the subprocess tests.
The fixture reads built-in samples and command arguments only. It exercises
local presentation, with no evidence about live collection, actual savings,
production assembly or crash recovery.
