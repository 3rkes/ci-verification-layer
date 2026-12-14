# Shared recount budget fixture

From the repository root, run `cd adapters/ci/wastebudgetpartitions && npm ci --offline && npm test`.

One fake preflight GET consumes one request. The frozen target plan reserves two run pages and one independent roster page. The control reserves one run page and two independent roster pages. A six-request allowance leaves five for the combined six-page traversal. A seven-request allowance fits exactly. Each allowance belongs to one in-memory transport.

This standalone P1 benchmark covers serial GETs against two fixed synthetic repositories. It measures request admission only. It provides no provider history, rate-limit estimate, savings estimate, or live policy recommendation.
