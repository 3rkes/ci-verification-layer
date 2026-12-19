"""Private orchestration for a lazy fetch_run_pages(scope, budget) provider."""
import json
import time
from pathlib import Path

from . import audit


class Budget:
    """Admit one opening attempt and six pages, each requiring a receipt."""
    max_pages = 6

    def __init__(self):
        self.attempts = 0
        self.before = self.after = None
        self.pending = False

    def begin(self, page):
        if self.pending or page != self.attempts or page > self.max_pages:
            raise audit.Stop("budget")
        if page:
            limit, left, reset = self.after or self.before
            if reset <= time.time() or left - 1 < (limit + 4) // 5:
                raise audit.Stop("reserve")
        self.pending = True
        self.attempts += 1

    def record(self, quota):
        limit, left, reset = quota
        now = time.time()
        if (not self.pending or any(type(n) != int for n in quota) or limit <= 0
                or not 0 <= left <= limit or not now < reset <= now + 3600):
            raise audit.Stop("quota_unknown")
        previous = self.after or self.before
        if previous:
            if limit != previous[0]:
                raise audit.Stop("quota_limit_changed")
            if reset < previous[2]:
                raise audit.Stop("quota_reset_rollback")
            if reset > previous[2]:
                if self.after is None:
                    raise audit.Stop("quota_first_reset_forward")
                raise audit.Stop("quota_reset_drift")
            if left >= previous[1]:
                raise audit.Stop("quota_remaining_nondecreasing")
            self.after = quota
        else:
            self.before = quota
        if left < (limit + 4) // 5:
            raise audit.Stop("reserve")
        self.pending = False


def checked_pages(scope, budget, fetch_run_pages):
    """Invoke only after private creation. Never expose provider exceptions."""
    try:
        for page, payload in enumerate(fetch_run_pages(scope, budget), 1):
            if budget.pending or budget.attempts != page + 1 or not budget.after:
                raise audit.Stop("quota_unknown")
            yield payload
    except audit.Stop:
        raise
    except Exception:
        raise audit.Stop("error") from None


def run(repo, destination, fetch_run_pages):
    try:
        ledger = Budget()
        with audit.create_output(Path(destination), private=True) as output:
            try:
                pages = checked_pages(repo, ledger, fetch_run_pages)
                inputs = audit.project_pages(repo, pages)
                code = "complete" if inputs["runs"] else "empty"
            except audit.Stop as stop:
                inputs = dict(runs=None, runs_with_retries=None)
                code = str(stop)
                if code not in {"budget", "reserve", "quota_unknown", "scope", "pagination",
                                "missing", "truncated", "denied", "throttle", "error",
                                "quota_header_missing", "quota_header_duplicate",
                                "quota_header_malformed", "quota_non_core",
                                "quota_limit_changed", "quota_reset_rollback",
                                "quota_first_reset_forward", "quota_reset_drift",
                                "quota_remaining_nondecreasing"}:
                    code = "error"
            complete = code in ("empty", "complete")
            # A shared bucket delta can include other clients.
            debits = ledger.before[1] - ledger.after[1] if ledger.after else None
            print(json.dumps(dict(code=code, complete=complete, inputs=inputs,
                                  attempts=ledger.attempts, primary_debits_observed=debits,
                                  before=ledger.before, after=ledger.after)), file=output)
        return 0 if complete else 1
    except (OSError, RuntimeError, ValueError):
        return 2
