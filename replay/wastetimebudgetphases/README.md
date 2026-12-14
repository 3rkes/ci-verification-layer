# Synthetic report deadline replay

From the repository root run `node --test replay/wastetimebudgetphases/phases.test.js`. The fixture uses the existing offline replay runner and handwritten clock readings and receipts. The budget is 900 synthetic seconds. A current JSON and Markdown commit must each be observed before the deadline. Incomplete cases retain the verified output and replay miss. These observations cover only the named synthetic cases. They provide no pilot timing, billing or savings measurement.
