# #677: One deadline from request preparation to caller output

Offline source review at `c29bd280b4ef37089c502f74ccf6e1f015ab2b85`. No runtime test, measurement, customer code, or repository write.

| Stage | Checked behavior | Production acceptance under #6 |
|---|---|---|
| Request preparation | The provisional CLI bounds and parses its diff input, then marshals the request before starting its 3-second context (`cli/main.go:89–107`). | The caller starts a monotonic deadline before preparation. A slow input is charged to the same budget. |
| Transport | The CLI attaches that context to its request; it covers the request and subsequent response handling, not earlier preparation (`cli/main.go:105–131`). | Budget is not renewed by starting transport. Do not count service time a second time inside the transport interval. |
| Service validation | The handler derives a timeout from `req.Context()` before reading and validating the body and rechecks expiry after the selector result (`services/selection/httpapi/handler.go:57–114`). An earlier deadline is honored if it actually exists in the service request context; the CLI code does not prove a deadline is propagated over HTTP. | The server’s guard complements, not replaces, the caller’s complete deadline. Missing or uncertain evidence still runs the full suite. |
| Verified output | The CLI checks expiry after parse and optional inventory formatting, before returning the decision (`cli/main.go:125–132`). The handler checks before `write`, which does not establish that output completes before expiry. | Charge final validation, durable reasons, and committing selected output to the caller’s deadline; do not expose a partial selection if the deadline expires before commit. |

Hand-worked positive: 450 ms preparation + 1,430 ms transport including the service + 250 ms caller validation/evidence + 200 ms output = 2,330 ms. Timing permits selection only if all other gates pass. Negative: 800 + 1,850 + 180 + 200 = 3,030 ms, while a timer started after preparation sees just 2,230 ms. Even a valid answer that is ready at 2,830 ms is too late if output commits at 3,030 ms; caller must run the full suite. Neither case is a performance result. This reconciles #658 and leaves end-to-end caller/service wiring and the timing harness in #6. #44 remains a separate recorded-history replay gate.
