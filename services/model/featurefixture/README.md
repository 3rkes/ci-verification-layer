# Synthetic feature completeness

From the repository root, run the fixture with Python 3:

```sh
python3 -B -m unittest discover -s services/model/featurefixture -p 'test_*.py' -v
```

The test owns one hand-written record. Change size, files touched and recent failure rate are already normalized to [0, 1]. Each carries its own measurement time in UTC epoch seconds. The caller supplies the inclusive reference window from `window_start` to `as_of`. The example uses [100, 110] and never reads the clock.

`validate` returns an empty dictionary when every required field passes. Otherwise it returns the first problem for each affected field. A malformed record or reference window raises `ValueError`. A measured zero passes the same checks as every other value. Extra fields are ignored.

These offline tests establish completeness handling for this synthetic schema only. They perform no training, scoring or test selection, use no recorded PR history and provide no evidence of production readiness, savings or miss rates. The area runner discovers package manifests. Run the command above explicitly for this standalone fixture.
