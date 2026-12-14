# Synthetic bounded metadata pages

From this folder run `npm ci --offline --ignore-scripts --no-audit --no-fund` then `npm test`. The existing Standard Integration route can discover this package and print each TAP case name.

The fixture accepts an iterable of requested page sources and an integer byte ceiling from 1 through 4096 per page. Each reached source fills the caller's bounded byte view synchronously, returns zero at EOF, and is closed exactly once. The caller owns unvisited sources. A missing source marks an expected but unavailable page. Only a complete JSON object containing exactly an ids array of positive safe integers contributes a page, including an explicitly empty array. Repeated top-level members, including escaped spellings of the same key, produce WRONG_SCHEMA. A partial result contains completed pages and a fixed diagnostic code.

The synthetic ASCII inputs have one byte per character. The test table records the expected body bytes and every offered read size, including the EOF probe for the 11-byte exact fit. The over-limit cases stop at byte 12. Each failure follows a valid page and precedes an untouched sentinel.

This is offline decoder evidence only. Hosted Integration evidence requires the job URL and matching tested commit with the named TAP results. Provider behavior, customer history, savings and production readiness are outside this fixture.
