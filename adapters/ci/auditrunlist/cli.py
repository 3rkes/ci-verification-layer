"""Wire the operator to the anonymous run-list adapter."""
from services.ingest.auditoperator import operator_run

from .transport import fetch_run_pages, valid


def main(args):
    if len(args) != 4 or args[:2] != ["--live", "--approved-public"]:
        return 2
    if not args[2].isascii() or not valid(args[2].lower()):
        return 2
    return operator_run.run(args[2].lower(), args[3], fetch_run_pages)
