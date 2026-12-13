# Offline shadow export fixture

From the repository root, run with Python 3 and its standard library:

```sh
cd services/shadow/exportfixture
python3 -I export.py
python3 -B -m unittest -v test_export
```

The command writes a single JSON object to stdout. Three repository-owned
records represent one complete synthetic run. One selected failure and one
unselected failure exercise the miss count. The scope and run ID are fixed
fixture literals. The test checks the entire decoded object, empty stderr,
and absence of each nested private marker in stdout.

This covers only the bundled input and local serialization. Production export,
live publication, real miss rates and savings are outside its evidence.

The shadow workflow discovers the private package manifest and runs the same
Python test via `npm test`. The lockfile contains zero dependencies. To check
manifest discovery and run the fixture offline from the repository root:

```sh
npm_config_offline=true bash .github/scripts/run-area-tests.sh services/shadow/exportfixture
```
