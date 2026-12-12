"""Offline intake of one report using independently supplied provenance and inventory."""
import hashlib
import io
import json
import re
import stat
from decimal import Decimal
from xml.etree import ElementTree
from zipfile import BadZipFile, ZIP_DEFLATED, ZIP_STORED, ZipFile

from survey import SOURCES

MAX_BYTES = 256 * 1024
MAX_TRIALS = 1000


def require(condition):
    if not condition:
        raise ValueError("incomplete or unsupported report evidence")


def positive(value):
    return type(value) is int and value > 0


def trial_key(test_id, trial):
    require(isinstance(test_id, str) and re.fullmatch(r"[A-Za-z0-9_./:\[\]-]{1,160}", test_id))
    require(positive(trial))
    return test_id, trial


def unique_fields(pairs):
    result = dict(pairs)
    require(len(result) == len(pairs))
    return result


def json_rows(text):
    # Scan structural tokens outside quoted strings before invoking the decoder.
    depth = 0
    for token in re.finditer(r'"(?:[^"\\]|\\.)*"|[\[\]{}]', text):
        if token[0] in ("[", "{"):
            depth += 1
            require(depth <= 3)
        elif token[0] in ("]", "}"):
            depth -= 1
            require(depth >= 0)
    rows = json.loads(text, object_pairs_hook=unique_fields)
    require(isinstance(rows, list))
    for row in rows:
        require(isinstance(row, dict) and set(row) == {"test_id", "trial", "outcome", "duration_ms"})
        yield row["test_id"], row["trial"], row["outcome"], row["duration_ms"]


def junit_rows(text):
    # UTF-8 text only, no declarations, entities, comments or processing instructions.
    require("<!" not in text and "<?" not in text and "&" not in text)
    depth = 0
    counts = dict(tests=0, failures=0, errors=0, skipped=0)
    for event, el in ElementTree.iterparse(io.StringIO(text), events=("start", "end")):
        if event == "start":
            depth += 1
            require(depth <= 3 and el.tag in ({"testsuite"}, {"testcase"}, {"failure", "error"})[depth-1])
            continue
        require(not (el.tail or "").strip())
        if el.tag in ("testcase", "testsuite"):
            require(not (el.text or "").strip())
        if el.tag == "testsuite":
            require(set(el.attrib) <= counts.keys() | {"name"})
            for field, actual in counts.items():
                if field in el.attrib:
                    require(el.attrib[field] == str(actual))
        if el.tag == "testcase":
            counts["tests"] += 1
            if len(el):
                counts["failures" if el[0].tag == "failure" else "errors"] += 1
            require(set(el.attrib) == {"name", "trial", "time"} and len(el) <= 1)
            require(re.fullmatch(r"[1-9][0-9]{0,5}", el.attrib["trial"]))
            require(re.fullmatch(r"[0-9]{1,8}(\.[0-9]{1,3})?", el.attrib["time"]))
            yield (el.attrib["name"], int(el.attrib["trial"]), "failed" if len(el) else "passed",
                   int(Decimal(el.attrib["time"]) * 1000))
        depth -= 1


def normalize(payload, binding, inventory):
    """Caller independently verifies binding, report digest and complete trial roster."""
    require(isinstance(payload, bytes) and 0 < len(payload) <= MAX_BYTES)
    require(set(binding) == {"repository", "pr", "base", "head", "tested_sha", "run",
                             "attempt", "artifact", "filename", "sha256"})
    require(binding["repository"] in SOURCES and
            all(positive(binding[k]) for k in ("pr", "run", "attempt", "artifact")))
    require(all(isinstance(binding[k], str) and re.fullmatch("[0-9a-f]{40}", binding[k])
                for k in ("base", "head")) and binding["tested_sha"] == binding["head"])
    require(hashlib.sha256(payload).hexdigest() == binding["sha256"])
    filename = binding["filename"]
    require(isinstance(filename, str) and re.fullmatch(r"[\w-]{1,80}\.(xml|json)", filename, re.ASCII))
    require(isinstance(inventory, (tuple, list)) and 0 < len(inventory) <= MAX_TRIALS)
    expected = {trial_key(*pair) for pair in inventory}
    require(len(expected) == len(inventory))
    if payload.startswith(b"PK"):
        try:
            with ZipFile(io.BytesIO(payload)) as archive:
                require(len(archive.infolist()) == 1)
                item = archive.infolist()[0]
                require(item.orig_filename == filename and not item.flag_bits & 1 and
                        item.compress_type in (ZIP_STORED, ZIP_DEFLATED) and
                        stat.S_IFMT(item.external_attr >> 16) in (0, stat.S_IFREG) and
                        0 < item.file_size <= min(MAX_BYTES, 32 * item.compress_size))
                with archive.open(item) as member:
                    payload = member.read(MAX_BYTES + 1)
                require(len(payload) == item.file_size)
        except BadZipFile:
            raise ValueError("invalid report archive") from None
    text = payload.decode("utf-8")
    rows = json_rows(text) if filename.endswith(".json") else junit_rows(text)
    normalized = {}
    for test_id, trial, outcome, duration in rows:
        key = trial_key(test_id, trial)
        require(key in expected and key not in normalized and outcome in ("passed", "failed"))
        require(type(duration) is int and 0 <= duration <= 86400000)
        normalized[key] = dict(test_id=test_id, trial=trial, outcome=outcome, duration_ms=duration)
    require(normalized.keys() == expected)
    return dict(binding=binding.copy(), observations=[normalized[k] for k in sorted(normalized)])


def receive(deliveries, payload, binding, inventory):
    report = normalize(payload, binding, inventory)
    key = tuple(binding[k] for k in ("repository", "run", "attempt", "artifact"))
    if key in deliveries:
        require(deliveries[key] == report)
        return False
    deliveries[key] = report
    return True
