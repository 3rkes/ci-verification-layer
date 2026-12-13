# Nightly safety-net display fixture

Open `dashboard/nightfixture/index.html` directly in a browser. All five nights
and their counts are invented for this repository. Missing means no observed
run. Late means the expected evidence is overdue. Incomplete means the report
is partial. Each leaves the miss count unknown. For the two verified nights,
the fixture assumes a complete full-suite comparison matched to the tested
revision. One found zero missed failures and the other found two.

From the repository root, run:

```sh
python3 dashboard/nightfixture/test_display.py -v
```

The standard-library test reads the shipped HTML and checks every row. It
covers the displayed labels and counts only. The fixture does not collect or
classify runs, match revisions, or establish an observed miss rate.
