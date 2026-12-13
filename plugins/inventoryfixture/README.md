# Runner inventory completeness fixture

From the repository root, run the offline tests with Python 3.7+:

    python3 -B -m unittest discover -s plugins/inventoryfixture -v

The fake runner compares synthetic discovery rows with a separately authored manifest of stable case keys and literal runner IDs. The count includes distinct case keys in rows with both fields. Completeness also requires finished discovery, exact agreement with the manifest and one occurrence per case and ID.

This fixture exercises discovery accounting only. It provides no evidence of real runner discovery, stable ID issuance, test execution, selection safety, savings or miss rates.
