Call Validate with in-memory changes using selection.v1 status names. Each result gives the before and after path, in input order. Added and deleted files have one absent side. A rename requires two distinct paths. Each path may belong to only one record, including both rename endpoints. An invalid record rejects the entire batch. An empty batch yields zero pairs.

Paths are case-sensitive UTF-8 repository-relative names of up to 1024 Unicode code points. Empty, dot and parent components, backslashes, drive prefixes, ASCII controls, DEL and the replacement character are rejected. Validation preserves the original spelling and performs no path cleanup, file access or existence checks.

From services/selection run `go test -count=1 ./pathchange`. Fixtures are synthetic. The package only validates path records. Diff completeness, request deadlines, full-suite fallback, scores and stored skip reasons belong to the selector and its caller.
