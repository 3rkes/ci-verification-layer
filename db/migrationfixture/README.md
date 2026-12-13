# Migration repeatability fixture

Run from the repository root with Python 3 and its standard library.

```sh
python3 -B -m unittest discover -s db/migrationfixture -p 'test_*.py' -v
```

The four cases start from a hand-written pre-migration snapshot, a partial row backfill, a completed backfill with a pending version update, and a completed migration. Each applies the in-memory operation twice and checks the full snapshot after each application. The expected result preserves row order, identifiers, and an existing explicit mode.

The synthetic version numbers, rows, and mode defaults belong to this fixture. These checks demonstrate convergence for the listed states only. Database SQL, transaction rollback, process crashes, concurrency, and deployment behavior are outside their evidence.
