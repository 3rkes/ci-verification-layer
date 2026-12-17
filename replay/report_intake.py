"""Offline intake of one report using independently supplied provenance and inventory."""
import hashlib
import io
import json
import re
import stat
import zlib
from decimal import Decimal
from xml.etree import ElementTree
from zipfile import BadZipFile, ZIP_DEFLATED, ZIP_STORED, ZipFile

from survey import SOURCES

MAX_BYTES = 5_000_000
CHUNK = 64 * 1024
MAX_TRIALS = 1000


def require(condition):
    if not condition:
        raise ValueError("incomplete or unsupported report evidence")


def bounded_read(source, limit):
    data = bytearray()
    while True:
        size = min(CHUNK, limit - len(data) + 1)
        part = source.read(size)
        require(isinstance(part, bytes) and len(part) <= size)
        if not part:
            return data
        data.extend(part)
        require(len(data) <= limit)


def read_member(stream, item):
    # Validate the actual deflate end and expanded length independently of the ZIP directory.
    remaining = item.compress_size
    limit = min(MAX_BYTES, remaining * 32)
    result = bytearray()
    decoder = zlib.decompressobj(-15) if item.compress_type == ZIP_DEFLATED else None
    while remaining:
        chunk = stream.read(min(CHUNK, remaining))
        require(chunk)
        remaining -= len(chunk)
        output = decoder.decompress(chunk, limit - len(result) + 1) if decoder else chunk
        result.extend(output)
        require(len(result) <= limit)
    if decoder:
        require(decoder.eof and not decoder.unused_data and not decoder.unconsumed_tail)
    require(len(result) == item.file_size and zlib.crc32(result) == item.CRC)
    return result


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
    require("\x00" not in text and "<!" not in text and "<?" not in text and "&" not in text)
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
    if not isinstance(payload, bytes):
        payload = bounded_read(payload, MAX_BYTES)
    require(0 < len(payload) <= MAX_BYTES)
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
            stream = io.BytesIO(payload)
            with ZipFile(stream) as archive:
                require(len(archive.infolist()) == 1)
                item = archive.infolist()[0]
                require(item.orig_filename == filename and not item.flag_bits & 1 and
                        item.compress_type in (ZIP_STORED, ZIP_DEFLATED) and
                        stat.S_IFMT(item.external_attr >> 16) in (0, stat.S_IFREG) and
                        0 < item.file_size <= min(MAX_BYTES, 32 * item.compress_size))
                with archive.open(item):
                    payload = read_member(stream, item)
        except (BadZipFile, zlib.error):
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
    key = tuple(binding[k] for k in ("repository", "run", "attempt", "artifact"))
    for prior_key, prior in deliveries.items():
        same_pr = all(prior["binding"][k] == binding[k] for k in ("repository", "pr"))
        require(not same_pr or prior_key == key)
    report = normalize(payload, binding, inventory)
    if key in deliveries:
        require(deliveries[key] == report)
        return False
    deliveries[key] = report
    return True
