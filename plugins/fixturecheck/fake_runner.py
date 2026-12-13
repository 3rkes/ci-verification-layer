"""Repository-owned synthetic runner for the event-sink failure fixture."""

import argparse
import sys


class SyntheticSink:
    def __init__(self, mode):
        if mode == "init-error":
            raise OSError("synthetic initialization failure")
        self.mode = mode
        self.written = 0

    def write(self, line):
        if self.mode == "write-error" and self.written == 1:
            raise OSError("synthetic second-write failure")
        print("event", line, file=sys.stderr)
        self.written += 1


def run(outcome, mode):
    sink = None
    if mode != "off":
        try:
            sink = SyntheticSink(mode)
        except OSError as error:
            print(error, file=sys.stderr)

    attempts = [("smoke", 1, "passed"), ("retry", 1, "failed"), ("retry", 2, outcome)]
    for test, attempt, status in attempts:
        line = f"{test} {attempt} {status}"
        print(line)
        if sink is not None:
            try:
                sink.write(line)
            except OSError as error:
                print(error, file=sys.stderr)
                sink = None

    return 0 if outcome == "passed" else 1


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("outcome", choices=("passed", "failed"))
    parser.add_argument("sink", choices=("off", "healthy", "init-error", "write-error"))
    args = parser.parse_args()
    sys.exit(run(args.outcome, args.sink))
