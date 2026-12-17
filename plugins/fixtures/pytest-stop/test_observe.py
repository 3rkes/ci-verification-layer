import unittest

from observe import Observation, observe


class StopTests(unittest.TestCase):
    def test_stop_frontier(self):
        collected = ("A", "B", "C")
        prefix = (("start", "A"), ("terminal", "A", "failed"), ("start", "B"))
        finish = (("start", "C"), ("terminal", "C", "passed"))
        completed = prefix + (("terminal", "B", "passed"),) + finish
        skipped = prefix + (("terminal", "B", "skipped"),) + finish
        stop = (("stop",),)

        for name, events, status, stopped, skips, unfinished, untouched, complete in (
            ("limit", prefix + stop, 1, True, (), ("t2",), ("t3",), False),
            ("completed", completed, 1, False, (), (), (), True),
            ("explicit skip", skipped, 1, False, ("t2",), (), (), True),
            ("late stop", completed + stop, 1, True, (), (), (), False),
            ("supplied exit", prefix + stop, 0, True, (), ("t2",), ("t3",), False),
            ("no stop", prefix, 1, False, (), ("t2",), ("t3",), False),
        ):
            with self.subTest(name=name):
                result = observe(collected, events, status)
                self.assertEqual(
                    result,
                    Observation(status, stopped, ("t1",), skips, unfinished, untouched),
                )
                self.assertIs(result.complete, complete)
                for raw in collected:
                    self.assertNotIn(repr(raw), repr(result))
