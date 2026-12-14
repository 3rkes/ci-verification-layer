# Same-revision test aliases

From services/selection, run the named local fixture with:

    go test -count=1 -v -run '^TestSameRevisionTestAliases$' ./wastealiasevidence

The two independent stable IDs left and right share a display name and retain 5 and 7 synthetic ticks in every case. Duplicate deliveries of a verified rename resolve the old and new IDs for one execution to 11 ticks once. Without an alias, or with only a different revision's alias, 11 ticks stay unassigned. Two old IDs pointing to the same new ID leave 11 + 13 = 24 ticks unassigned. All inputs and durations are synthetic and local to this test.
