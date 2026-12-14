# Synthetic quota snapshot

Pass a single synthetic record to `attest(snapshot, invokedAt, expectedOrigin, response)`.
Supply invocation time, opaque origin string and synthetic response independently.
All times are nonnegative safe integer seconds on one synthetic timeline. The
local policy accepts observations up to 60 seconds old, limiting how long a
previous count can influence planning even if reset is distant. Reset must be
strictly later than invocation and at most 3600 seconds after observation.
The hour is a synthetic fixture bound. Remaining must be positive and at most limit.
Only an explicit `ok` can yield `plan-only`. A `rate-limited` response ends
the invocation immediately. The function performs no I/O or request arithmetic.

Run the [named Integration tests](quota.test.js) offline from the repository root:

```sh
npm_config_offline=true npm_config_audit=false bash .github/scripts/run-area-tests.sh adapters/ci/wastequotasnapshot
```
