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
The shadow workflow's manifest-based runner does not discover this Python
standard-library test. Run the command above directly.
