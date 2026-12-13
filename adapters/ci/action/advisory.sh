#!/usr/bin/env bash
# Each output describes a separate observation. A CLI error must not erase
# a miss already present in a matching report.
python3 -I "$GITHUB_ACTION_PATH/entry.py" || true
if [[ -n "${CLI_FIXTURE:-}" ]]; then
  python3 -I "$GITHUB_ACTION_PATH/cli_advisory.py" || true
fi
