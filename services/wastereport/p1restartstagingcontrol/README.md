# Standalone P1 report: restart at the acceptance boundary

A writer has finished both local files for generation B. A fresh reader must
decide which report and evidence to expose. Each case starts with an accepted
A and uses identical A and B bytes. The cases differ only in whether the writer
finishes accepting B before it exits. The fixture's private acceptance record
binds a generation to its synthetic elapsed seconds. The record layout and
the abbreviated reports are local worksheet conventions.

## Hand-derived expectations

| Writer exit point | B on disk (text / JSON) | Accepted after restart | Reader's text / JSON | Accepted elapsed seconds |
|---|---|---|---|---|
| Interrupted after the second write, before evidence review | 7 / 7 | A | 3 / 3 | 540 (A) |
| Clean exit after successful evidence review and acceptance | 7 / 7 | B | 7 / 7 | 899 (B) |

All four report files end with LF. In the first case A remains the last
accepted generation. Assigning B a verdict or exposing either B file fails
the control even if the two staged totals agree. In the second case independent
readback of both B files precedes selection. Its synthetic clock spans
100 to 999 seconds, strictly under the 900-second target. The restarted
reader should recover that same evidence without accepting B a second time.

## Offline reproduction

From any directory on Linux with POSIX sh, mktemp and standard utilities,
paste the block. It uses a fresh temporary directory for each case. The
writer and restarted reader run in separate shells. Compare the two output
lines verbatim with the expected transcript below.

```sh
sh <<'SH'
set -eu
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
for cut in before after; do
  mkdir -p "$root/$cut/A" "$root/$cut/B"
  cd "$root/$cut"
  printf 'total=3\n' > A/report.txt
  printf '{"total":3}\n' > A/report.json
  printf 'A 540\n' > accepted
  status=0
  sh -eu -c '
    printf "total=7\n" > B/report.txt
    printf "{\"total\":7}\n" > B/report.json
    if [ "$1" = before ]; then exit 77; fi
    printf "total=7\n" | cmp - B/report.txt
    printf "{\"total\":7}\n" | cmp - B/report.json
    printf "B %s\n" "$((999 - 100))" > pending
    mv pending accepted
  ' writer "$cut" || status=$?
  case "$cut/$status" in before/77|after/0) ;; *) exit 1 ;; esac
  sh -eu -c '
    read -r gen seconds < accepted
    printf "%s staged=[%s | %s] selected=%s visible=[%s | %s] elapsed=%s\n" \
      "$1" "$(cat B/report.txt)" "$(cat B/report.json)" "$gen" \
      "$(cat "$gen/report.txt")" "$(cat "$gen/report.json")" "$seconds"
  ' reader "$cut"
done
SH
```

Expected transcript (the display omits each file's trailing LF):

```text
before staged=[total=7 | {"total":7}] selected=A visible=[total=3 | {"total":3}] elapsed=540
after staged=[total=7 | {"total":7}] selected=B visible=[total=7 | {"total":7}] elapsed=899
```

This models a process restart on an intact local filesystem. Power-loss
durability, concurrent publication and runtime recovery are outside its scope.
All counts and clock inputs are invented. This worksheet supplies no measured
provider evidence or D14 benchmark result.
