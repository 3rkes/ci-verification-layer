import unittest

from observe import observe


class ObservationTests(unittest.TestCase):
    def test_deselection_partition(self):
        items = ["synthetic-a", "synthetic-b", "synthetic-c", "synthetic-d"]
        a, b, c, d = items
        result = observe(items, [[a], [b, a]], [(c, "skipped"), (d, "failed")], 1)
        self.assertEqual(result, {
            "exit_status": 1,
            "deselected": ("case-1", "case-2"),
            "executed": ("case-3", "case-4"),
            "skipped": ("case-3",),
            "failed": ("case-4",),
            "conflicts": (),
            "full_run_complete": False,
            "misses": None,
        })

        empty = observe(items, [items], [], 5)
        self.assertEqual(empty["exit_status"], 5)
        self.assertEqual(len(empty["deselected"]), 4)
        for key in ("executed", "failed", "skipped", "conflicts"):
            self.assertEqual(empty[key], ())
        self.assertFalse(empty["full_run_complete"])
        self.assertIsNone(empty["misses"])

        full = observe(items, [], [(item, "passed") for item in items], 0)
        self.assertEqual(full["exit_status"], 0)
        self.assertEqual(len(full["executed"]), 4)
        self.assertTrue(full["full_run_complete"])
        for key in ("deselected", "failed", "skipped", "conflicts"):
            self.assertEqual(full[key], ())

    def test_conflicting_failure_survives(self):
        reports = [("hidden", "failed"), ("hidden", "skipped"), ("other", "failed")]
        for order in (reports, reversed(reports)):
            result = observe(["hidden", "other"], [["hidden"]], order, 0)
            self.assertEqual(result["conflicts"], ("case-1",))
            self.assertEqual(result["failed"], ("case-1", "case-2"))
            self.assertEqual(result["executed"], ("case-2",))
            self.assertEqual(result["skipped"], ())
            self.assertEqual(result["exit_status"], 0)
            self.assertFalse(result["full_run_complete"])
            self.assertIsNone(result["misses"])
            self.assertNotIn("hidden", repr(result))

    def test_incomplete_evidence(self):
        for reports, status in [
            ([], 0),
            ([("item", "unknown")], 0),
            ([("item", "passed"), ("extra", "failed")], 1),
            ([("item", "passed")], 2),
        ]:
            with self.subTest(reports=reports, status=status):
                result = observe(["item"], [], reports, status)
                self.assertFalse(result["full_run_complete"])
                self.assertIsNone(result["misses"])
                self.assertEqual(result["exit_status"], status)
