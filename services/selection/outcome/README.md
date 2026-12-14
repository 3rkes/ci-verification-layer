# Synthetic decision outcomes

From the repository root run `(cd services/selection && go test -count=1 ./outcome)`. The fixtures supply an elapsed duration from request receipt and an outcome for each attempt. Each row counts once, including unfinished attempts. The denominator for outcome fractions is Received.

Terminal counts valid decisions before the single three-second request deadline. FullSuite is the subset of Terminal reporting a full-suite fallback. Invalid includes malformed responses and negative elapsed times. A negative time makes the timeline invalid even for a reported timeout. Otherwise an explicit timeout or an observation at or beyond the deadline counts as Timeout. Before the deadline an unfinished or unrecognized result counts as Unknown.

DecisionLatency contains receipt-to-decision durations only for Terminal, including valid full-suite decisions. An empty sample has no latency estimate. The counters describe fake observations and do not infer that a full suite actually ran. The fixtures use no wall clock, live handler, or external data and establish no production latency, savings, or miss rate.
