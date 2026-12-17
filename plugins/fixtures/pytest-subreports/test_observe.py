import unittest

from observe import observe


class SubreportTests(unittest.TestCase):
    def test_failed_child_green_parent(self):
        result = observe(0, "passed", ["failed", "passed", "failed"])
        self.assertEqual(result.failed_children, ("child-1", "child-3"))
        self.assertEqual(result.affected_items, ("item-1",))
        self.assertEqual(result.parent, "passed")
        self.assertEqual(result.exit_code, 0)
        self.assertIsNone(result.selection_misses)

    def test_all_pass(self):
        result = observe(0, "passed", ["passed", "passed"])
        self.assertEqual(result.failed_children, ())
        self.assertEqual(result.affected_items, ())
        self.assertFalse(result.requires_full_suite)
        self.assertIsNone(result.selection_misses)

    def test_explicit_skip(self):
        result = observe(0, "passed", ["skipped"])
        self.assertEqual(result.skipped_children, ("child-1",))
        self.assertEqual(result.affected_items, ())
        self.assertIsNone(result.selection_misses)

    def test_missing_parent_terminal(self):
        result = observe(2, None, ["failed", "passed"])
        self.assertTrue(result.requires_full_suite)
        self.assertIsNone(result.parent)
        self.assertEqual(result.exit_code, 2)
        self.assertEqual(result.failed_children, ("child-1",))
        self.assertEqual(result.affected_items, ("item-1",))
        self.assertIsNone(result.selection_misses)

    def test_passing_sibling_after_failure(self):
        result = observe(1, "failed", ["failed", "passed"])
        self.assertEqual(result.failed_children, ("child-1",))
        self.assertEqual(result.affected_items, ("item-1",))
        self.assertEqual(result.parent, "failed")
        self.assertEqual(result.exit_code, 1)
        self.assertIsNone(result.selection_misses)
