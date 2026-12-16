# #672: Reject noncanonical change paths before narrow advice

Offline source inspection at `c29bd280b4ef37089c502f74ccf6e1f015ab2b85`. No network tests, probing, repository writes or execution. The cases below use checked-in inputs and test assertions only.

Positive: the checked-in `api/examples/request.json` represents a rename from `src/basket.py` to `src/cart.py`. Both are canonical repository-relative path strings, and the typed request supplies the required status and two endpoints. `services/selection/httpapi/contract.go:62–72,120–177` checks each endpoint and the exact fields before a change can reach the selector. The rename remains one structured change, not an assumed single-file modification.

Negative: use the existing `TestDecode` parent-relative path case in `services/selection/httpapi/handler_test.go:77–92`. With an otherwise recognized request binding, the decoder rejects the change before advice, and the handler responds with `invalid_data` full-suite fallback rather than treating the noncanonical entry as a different repository path. A request whose binding cannot be decoded instead receives a plain bad-request response; caller still runs the full suite. A late, otherwise recognizable request may be classified as timeout. No live reproduction or payload supplied.

The provisional CLI bounds and validates NUL-delimited path components before making the request (`cli/main.go:89–104`), but a bare path list does not convey rename roles or prove complete change closure. Canonical string shape and uniqueness do not authenticate the endpoints. #6 owns the production handoff of the trusted typed change set and fallback on ambiguity or missing evidence; this is not a separate implementation or a recorded replay. #44 remains separate.
