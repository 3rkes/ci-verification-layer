import subprocess
import sys
import unittest
from pathlib import Path


RUNNER = Path(__file__).with_name("fake_runner.py")


class SinkFailureTest(unittest.TestCase):
    def test_native_attempts_and_exit(self):
        for outcome, exit_code in (("passed", 0), ("failed", 1)):
            native = [b"smoke 1 passed\n", b"retry 1 failed\n",
                      f"retry 2 {outcome}\n".encode()]
            events = [b"event " + line for line in native]
            diagnostics = {
                "off": [],
                "healthy": events,
                "init-error": [b"synthetic initialization failure\n"],
                "write-error": [events[0], b"synthetic second-write failure\n"],
            }
            for mode, stderr in diagnostics.items():
                with self.subTest(outcome=outcome, sink=mode):
                    result = subprocess.run(
                        [sys.executable, "-I", str(RUNNER), outcome, mode],
                        capture_output=True, timeout=10,
                    )
                    self.assertEqual(result.returncode, exit_code)
                    self.assertEqual(result.stdout, b"".join(native))
                    self.assertEqual(result.stderr, b"".join(stderr))


if __name__ == "__main__":
    unittest.main()
