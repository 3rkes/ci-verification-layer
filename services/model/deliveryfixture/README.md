# Repeat delivery fixture

Each History represents one repository-owned synthetic run/test pair. An attempt
number identifies one execution. A higher attempt is a retry even if delivered
first. Repeated evidence within an attempt is idempotent. Different normalized
outcomes for the same attempt preserve the original and conflicting evidence
in arrival order and leave the outcome unknown. A missing attempt has empty
evidence. An explicitly unknown observation retains its own enum value.

From the repository root, run the five standard-library tests offline:

```sh
python3 -B -m unittest discover -s services/model/deliveryfixture -v
```

The selection area runner discovers package manifests. Run the focused command
directly to exercise this standalone fixture. These simulated cases cover only
in-memory classification. Recorded replay, measured savings, miss rates,
production policy and live activation are outside their evidence scope.
