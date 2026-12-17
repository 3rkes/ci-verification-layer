-- Design fixture. Seconds are exact. Rates are invented USD cents per minute.
WITH jobs(job, seconds, rate) AS (
  VALUES ('fractional', 45, 8), ('unpriced', 30, NULL),
         ('untimed', NULL, 12), ('measured-zero', 0, 8)
), cases(label) AS (
  VALUES ('mixed'), ('zero-only'), ('no-rates'), ('untimed-only')
), inputs AS (
  SELECT label, seconds, CASE WHEN label <> 'no-rates' THEN rate END AS rate
  FROM cases CROSS JOIN jobs
  WHERE label IN ('mixed', 'no-rates')
     OR (label = 'zero-only' AND job = 'measured-zero')
     OR (label = 'untimed-only' AND job = 'untimed')
  UNION ALL
  VALUES ('fractional-rates', 15, 8), ('fractional-rates', 45, 12),
         ('fractional-rates', 30, NULL),
         ('zero-rate', 60, 0), ('zero-rate', 30, NULL),
         ('all-unpriced', 60, NULL), ('all-unpriced', 30, NULL)
)
SELECT label, count(*) AS observed_rows, count(seconds) AS timed_rows,
       sum(seconds) AS timed_seconds, sum(seconds) / 60.0 AS timed_minutes,
       count(seconds * rate) AS priced_timed_rows,
       sum(CASE WHEN rate IS NOT NULL THEN seconds END) AS priced_seconds,
       sum(seconds * rate) / 60.0 AS modeled_subtotal_cents
FROM inputs GROUP BY label ORDER BY label;
