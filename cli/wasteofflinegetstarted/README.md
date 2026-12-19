# Offline waste quickstart

This standalone fixture reads one synthetic local observation. It demonstrates the cold CLI experience in isolation. Full product assembly is outside its scope.

From this folder on Linux with Node.js installed, run this in a shell:

```sh
src=$(pwd -P)
node_bin=$(command -v node)
work=$(mktemp -d)
cd "$work"
env -i "$node_bin" "$src/cli.cjs" "$src/fixture.json" > report.json
cat report.json
```

The only report is `./report.json`, captured from stdout. Expect exit 0, empty stderr, and exactly this line:

```json
{"status":"partial","observedWasteMinutes":7,"totalWasteMinutes":null}
```

Seven minutes were observed. The full total is unknown. In the same directory, run the missing-input control:

```sh
env -i "$node_bin" "$src/cli.cjs" ./missing.json > report.json
rc=$?
test "$rc" -eq 1 && test ! -s report.json
```

Stderr reads `Local input is missing or unreadable.` Shell redirection truncates the previous report before invocation. Run `npm test` from the source folder for named subprocess checks.
