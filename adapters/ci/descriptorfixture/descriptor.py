"""Offline matcher for normalized, synthetic descriptor metadata."""

from dataclasses import dataclass
import re


MAX_DESCRIPTORS = 128
MAX_REPOSITORY_LENGTH = 140
MAX_REPORT_NAME_LENGTH = 128
MAX_ID = (1 << 63) - 1
REPORT_NAMES = frozenset({"junit.xml"})
IDENTITY_FIELDS = ("repository", "workflow_id", "commit", "run_id", "attempt")
IDENTITY_KEYS = frozenset(IDENTITY_FIELDS)
DESCRIPTOR_KEYS = IDENTITY_KEYS | {"report_name"}


@dataclass(frozen=True)
class CandidateDescriptor:
    repository: str
    workflow_id: int
    commit: str
    run_id: int
    attempt: int
    report_name: str


def _valid_identity(record):
    repository = record["repository"]
    commit = record["commit"]
    return (
        type(repository) is str
        and 1 <= len(repository) <= MAX_REPOSITORY_LENGTH
        and re.fullmatch(r"[A-Za-z0-9_-]+/[A-Za-z0-9_.-]+", repository)
        is not None
        and repository.split("/")[1] not in {".", ".."}
        and type(commit) is str
        and len(commit) == 40
        and re.fullmatch(r"[0-9a-f]{40}", commit) is not None
        and all(
            type(record[key]) is int and 1 <= record[key] <= MAX_ID
            for key in ("workflow_id", "run_id", "attempt")
        )
    )


def candidate_descriptor(expected, report_name, descriptors):
    """Return the unique candidate, or None if the lookup is indeterminate."""
    if (
        type(expected) is not dict
        or expected.keys() != IDENTITY_KEYS
        or not _valid_identity(expected)
        or type(report_name) is not str
        or not 1 <= len(report_name) <= MAX_REPORT_NAME_LENGTH
        or report_name not in REPORT_NAMES
        or type(descriptors) is not list
        or len(descriptors) > MAX_DESCRIPTORS
    ):
        return None

    candidate = None
    for record in descriptors:
        if (
            type(record) is not dict
            or record.keys() != DESCRIPTOR_KEYS
            or not _valid_identity(record)
        ):
            return None

        name = record["report_name"]
        if type(name) is not str or not 1 <= len(name) <= MAX_REPORT_NAME_LENGTH:
            return None
        if name != report_name:
            continue

        if candidate is not None or any(
            record[key] != expected[key] for key in IDENTITY_FIELDS
        ):
            return None
        candidate = CandidateDescriptor(**record)
    return candidate
