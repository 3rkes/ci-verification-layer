# Retry history retention

The shadow workflow discovers this private package under services/safetynet. Its TAP output names the passing-retry, unknown-attempt and conflicting-redelivery cases. Run the same checks from the repository root with:

    npm_config_offline=true bash .github/scripts/run-area-tests.sh services/safetynet/retryretainfixture

All timestamps, observations and attribution updates are synthetic. The in-memory stand-in fixes the decision, skipped test and run scope so the tests isolate retry history. They check each retained row and its original occurrence clock across a later calendar day. An unknown attempt remains visible and keeps the comparison incomplete.

Production identity binding, clock provenance, durable storage, causal attribution, delivery and the 24-hour target remain unverified. The fixture executes no customer run and reads no external data.
