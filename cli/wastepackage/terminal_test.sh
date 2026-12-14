#!/bin/sh
set -eu
bin=$1
"$bin" --fixture >stdout 2>stderr
printf '%s\n' 'synthetic packaging fixture; waste minutes unknown' >expected
cmp expected stdout
test ! -s stderr

for arg in '' '--report' '--fixture extra'; do
    status=0
    # The fixed cases intentionally expand to zero, one and two arguments.
    "$bin" $arg >stdout 2>stderr || status=$?
    test "$status" -eq 2
    test ! -s stdout
    printf '%s\n' 'usage: wastepackage --fixture' >expected
    cmp expected stderr
done
