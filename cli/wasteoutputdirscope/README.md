# Offline report output directory control

Run `npm test --prefix cli/wasteoutputdirscope` with Node 22.
The tests use fresh canonical sibling directories in an isolated, uncontended
temporary root. A fixed synthetic renderer writes two new files exclusively.
The request fixes the directory, scope and invocation before rendering.
The checks cover local fixture selection only. OS isolation, concurrent
filesystem changes and production report handling are outside their scope.
