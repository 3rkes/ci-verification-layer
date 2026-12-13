# Synthetic service readiness checklist

From the repository root, render the bundled fixture and run the complete localcheck suite with Python 3 (standard library only).

```sh
python3 -B infra/localcheck/checklist.py
python3 -B -m unittest discover -s infra/localcheck -v
```

Expected checklist output:

```text
Synthetic service readiness checklist
postgres: missing_input
clickhouse: offline
object_storage: evidence_unavailable
```

Each row describes only the repository-owned scenario in `fixture.json`. An absent service record means missing input. An explicit offline observation yields offline. An online observation with null evidence leaves evidence unavailable. An online observation with a passed or failed check yields `fixture_passed` or `fixture_failed`. Malformed or contradictory records raise an error.

The command reads only the bundled scenario and performs no service discovery or network probes. Results do not establish live availability, installation, production readiness, or spending. Provider, region and provisioning remain open under O4.
