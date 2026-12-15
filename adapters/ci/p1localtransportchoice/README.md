# Local transport choice fixture

This standalone control for issue #680 exercises the explicit mode boundary described in `adapters/ci/wasteacquisitiondesign/README.md` at commit `963b64ac7cd5a4301f150ea1ff37e120350ff167` (#667). All labels and capture values are private to this fixture.

`offline` reads a synthetic capture from an injected function. A malformed capture or reader exception ends that path with zero fake constructions and zero acquisitions. Omitting the mode rejects even the permitted route before either path starts. Only `fictional-acquire` with the exact route `fixture:amber` constructs the counter fake once and calls its `acquire` method once. A trailing slash changes the route and leaves both counters at zero.

From the repository root with Node.js 22, run `npm --prefix adapters/ci/p1localtransportchoice test`. No installation step is needed. Each named test checks the result and exact numbers of reads, constructions and acquisitions.
