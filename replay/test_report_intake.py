import hashlib
import io
import json
import unittest
from zipfile import ZipFile

from report_intake import MAX_BYTES, normalize, receive


def binding(data, name):
    return dict(repository="pytest-dev/pytest", pr=1, base="1"*40, head="2"*40,
                tested_sha="2"*40, run=11, attempt=1, artifact=10, filename=name,
                sha256=hashlib.sha256(data).hexdigest())


def archive(entries):
    stream = io.BytesIO()
    with ZipFile(stream, "w") as z:
        for name, data in entries:
            z.writestr(name, data)
    return stream.getvalue()


class ReportIntakeTest(unittest.TestCase):
    def test_junit_retry_and_redelivery(self):
        data = archive([("junit.xml", '<testsuite tests="2"><testcase name="add" trial="1" time="0.009">'
                         '<failure/></testcase><testcase name="add" trial="2" time="0.012">'
                         '<failure/></testcase></testsuite>')])
        args = (data, binding(data, "junit.xml"), [("add", 1), ("add", 2)])
        seen = {}
        self.assertTrue(receive(seen, *args))
        self.assertFalse(receive(seen, *args))
        rows = next(iter(seen.values()))["observations"]
        self.assertEqual([(r["trial"], r["outcome"], r["duration_ms"]) for r in rows],
                         [(1, "failed", 9), (2, "failed", 12)])

    def test_json_and_binding(self):
        data = json.dumps([dict(test_id="case", trial=1, outcome="passed", duration_ms=4)]).encode()
        meta = binding(data, "cases.json")
        self.assertEqual(normalize(data, meta, [("case", 1)])["observations"], json.loads(data))
        for change in [dict(tested_sha="3"*40), dict(sha256="0"*64), dict(attempt=0)]:
            with self.assertRaises(ValueError):
                normalize(data, meta | change, [("case", 1)])
        with self.assertRaises(ValueError):
            normalize(data, meta, [("case", 1), ("case", 2)])

    def test_rejected_formats_and_limits(self):
        for name, data in [
            ("case.xml", b'<!DOCTYPE testsuite><testsuite/>'),
            ("case.xml", b'<testsuite><testcase name="x" trial="1" time="NaN"/></testsuite>'),
            ("case.xml", b'<testsuite tests="2"><testcase name="x" trial="1" time="0"/></testsuite>'),
            ("case.json", b'[[[[]]]]'), ("case.json", b' ' * (MAX_BYTES + 1)),
            ("case.json", archive([("case.json", "[]"), ("extra.json", "[]")])),
            ("case.json", archive([("other.bin", "[]")])),
        ]:
            with self.subTest(name=name, size=len(data)), self.assertRaises(ValueError):
                normalize(data, binding(data, name), [("x", 1)])
