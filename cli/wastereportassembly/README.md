# Synthetic report assembly

From the repository root, run the dependency-free Integration package default with Python 3.11+, Git and npm.

```sh
npm_config_offline=true bash .github/scripts/run-area-tests.sh cli/wastereportassembly
```

The default checks the pinned November transcript mapping, a dropped unknown-duration job with an unchanged 63-second subtotal, and a false complete label. These named controls use fixture data alone. They do not execute the approved components.

For the full run, use the patched base 967065433d320730ae1d9904b14d894bfbefae89 or a committed descendant. The pinned base and ancestry to the driver HEAD must be available in local Git history. The manifest records the actual HEAD and hashes of the Python driver and Go bridge. Supply three local checkouts and a local Go 1.23+ toolchain on PATH. The output directory must be new and its parent must already exist. Replace these example paths with your local checkouts at the pinned revisions: reader 948b2ec9e117fe8e8396d9ad3cd643615c7c2ec5, accounting ebe32a057575611771020bc410bbf87b6da92a5d, and renderer 58bf6bac6c8b1681f9c119df41ced1bc6f25a820.

```sh
READER_CHECKOUT=/path/to/pinned-reader \
ACCOUNT_CHECKOUT=/path/to/pinned-accounting \
RENDER_CHECKOUT=/path/to/pinned-renderer \
SYNTHETIC_OUTPUT=/tmp/new-synthetic-386 \
npm_config_offline=true bash .github/scripts/run-area-tests.sh cli/wastereportassembly
```

The driver verifies the pinned source directories and runs Go with external resolution disabled. It maps synthetic repo r to fixture/one, old to run 1, first/second to attempts 1/2, and build/missing/reversed to jobs 1/2/3. It groups the five deliveries into inert reader pages. Transcript throttle timing is outside this acceptance test. Coverage and allocations carry no evidence of complete days or prices.

The manifest binds the renderer outputs to their input and upstream observations. Both actual views omit repository/window and retry subtotal. Their independent presentation requirement in #382 remains open. The elapsed time measures synthetic driver entry through fsync of all three files and the output directory and parent. Hosted exact-source execution and real product timing remain unverified.
