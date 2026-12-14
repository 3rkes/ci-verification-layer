# Offline waste-report correlation fixture

Issue #585 uses a synthetic runner receipt as the trusted expectation. `bindReceipt` snapshots its invocation ID, scope ID and observed job count. It accepts only the `waste-report` kind and the explicit `read-only-offline` mode. Each scope ID denotes one fixed synthetic repository and window. The returned checker compares each supplied serialization independently with the receipt. Both must match exactly.

The fixture uses canonical text lines and compact JSON with fixed field order and a final LF. Its inputs are in-memory strings. It checks report metadata only. The fake runner exposes counted payload, provider and fallback operations so tests can detect accidental access on acceptance or rejection. Matching metadata establishes fixture correlation only. The receipt is assumed authentic and its IDs unique.

From the repository root with Node 22 and npm already available, run `cd adapters/ci/wastecorrelationcheck && npm test`. No install step is needed. A passing run must report every named case passing with zero failures or skips.
