# Waste action trace review

From the repository root run `cd replay && npm test`. For only the named controls run `node --test replay/wasteactiontracereview/trace.test.js` from the root. Both run offline with Node's built-in test runner. The Shadow workflow discovers replay/package.json and runs npm test.

The two report files are fictional candidate reports for a read-only review. The handwritten ledger in trace.test.js pins the suggestion, exact group, named jobs and limitation. jobs.json records synthetic start and end offsets in seconds. Atlas contributes 60 seconds and a measured zero. Its third job has no end observation and remains unknown. Ember also has 60 seconds and provides a plausible wrong-group control. The known total measures job time only.

This fixture checks the offline report contract. Pilot acceptance, production behavior and the outcome of the suggestion require separate evidence.
