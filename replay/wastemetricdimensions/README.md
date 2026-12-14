# Waste metric dimensions

Run `npm --prefix replay test` offline from the repository root. Shadow discovers the existing replay manifest and its Node test runner discovers `dimensions.test.js`. To run only these seven controls, use `node --test replay/wastemetricdimensions/dimensions.test.js`.

The fictional jobs record runner duration independently of their endpoints. Two 60-second jobs sum to 120 runner-seconds whether parallel, sequential or separated by a 30-second gap. Their observed job spans are respectively 60, 120 and 150 seconds, measured from the earliest start to the latest end. A missing endpoint leaves that span unknown. A missing runner duration leaves its sum unknown. JSON null means unknown and numeric zero means observed zero.

This offline P1 fixture checks arithmetic and labels only. The job records provide no actual workflow wall clock or billing data. The results establish neither pilot nor production acceptance and make no savings claim.
