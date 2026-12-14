# Waste report ordering fixture

From the repository root, run `node replay/wastereportorder/report.js` to print the fictional report. Run `node --test replay/wastereportorder/report.test.js` offline to reproduce both controls. The Shadow job discovers them through the existing `replay/package.json` test script.

Measured seconds rank highest first. Equal observations retain input order, so Quartz precedes Amber. Cedar has a measured zero and ranks last among measured groups. Willow has no observation and appears separately with a null duration. The negative control changes only Willow's duration to zero and checks that the same handwritten expectation rejects it.

This offline P1 fixture uses only checked-in synthetic observations. Its results establish neither pilot nor production acceptance.
