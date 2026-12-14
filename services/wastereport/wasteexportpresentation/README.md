# Local waste export index

From the repository root, with Go 1.23 on PATH, render the index beside a temporary copy of the fictional reports. The last two arguments describe the capture and scope requested by the reader, independently of either file.

```sh
cd services/wastereport/wasteexportpresentation
dir=$(mktemp -d)
cp testdata/orbit/report.* "$dir/"
go run . "$dir" capture-17 fictional-orbit/week-02 > "$dir/index.md"
cat "$dir/index.md"
```

Open the Markdown index in that directory to follow the relative links to `report.txt` (the human-readable count) and `report.json` (the structured record). The text summary and JSON record each identify the export and carry the same observed job count and history status. The example reports three observed jobs with partial history. Jobs outside the capture remain uncounted. Unknown coverage means the extent of the available history is unknown.

Each capture ID identifies one immutable export generation. Give each new pair a fresh capture ID, even for the same scope. Render the index freshly against the settled directory and keep both files unchanged while following its links. Missing, truncated, stale or inconsistent reports produce an error exit and no index content. This synthetic fixture models export discovery only.

Run the named acceptance cases from the repository root with the Platform runner:

```sh
GOFLAGS=-v .github/scripts/run-area-tests.sh services/wastereport/wasteexportpresentation
```
