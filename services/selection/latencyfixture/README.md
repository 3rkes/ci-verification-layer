# Synthetic selection latency fixture

Selection CI discovers TestLocalSmoke through go test -race ./... in the selection module. It sends 20 sequential POST requests at each inventory size (16 and 256 unique synthetic pytest IDs), concurrency 1, with one modified synthetic path. An injected in-process exchange decodes the inventory and returns every ID as selected. All 40 attempts count, including the first at each size. There are no retries or warmups.

Timing uses a monotonic clock from request construction through response-body reading, validation against the expected fixture response, and close. Each request has a three-second context deadline. Reaching that duration counts as a timeout even if the exchange returns success. Exchanges must cooperate with cancellation or finish bounded work. Response reads are capped at 1 MiB plus one overflow byte.

Each size reports requested and completed counts, HTTP/transport failures, invalid responses and timeouts separately. Empirical p95 is the sorted completed duration at one-based rank ceil(0.95 × completed). With zero completions p95 is undefined (the report's duration field is zero). Acceptance requires all 20 attempts to complete successfully and p95 strictly below one second at each size. The smoke result measures only the synthetic exchange and harness. Production latency for #6 requires separate evidence.
