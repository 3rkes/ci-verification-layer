# Synthetic P1 control for an occupied generation name

The trusted local publisher has already staged both candidate files in a private directory. In this design, publishing a generation means creating a directory symlink to that immutable pair. POSIX symlink creation claims the destination in one operation and reports EEXIST for an occupied name. A single local reader records accepted generations only after that operation succeeds. The list in the exercise models this reader's history.

| Synthetic observation | Expected collision | Expected fresh publication |
| --- | --- | --- |
| Candidate destination at publication | Already contains a foreign marker | Absent |
| Decision | Reject with EEXIST | Accept |
| Reader history | prior | prior, fresh |
| Prior text and JSON | Original bytes | Original bytes |
| Occupied destination | Same directory, marker and bytes | Still intact |
| Newly accepted pair | None | Both staged candidate files |

## Offline reproduction

Run this block from the repository root on a POSIX system with Python 3. It uses only the standard library and an automatically removed temporary directory. The acceptance checks use literal filenames, payloads and history. All evidence is synthetic.

```sh
python3 -I - <<'PY'
import errno
import os
from pathlib import Path
from tempfile import TemporaryDirectory

def publish(root, name, history):
    try:
        os.symlink("staged", root / name)
    except FileExistsError as error:
        return error.errno
    history.append(name)
    return 0

def contents(directory):
    return {p.name: p.read_bytes() for p in directory.iterdir()}

with TemporaryDirectory() as tmp:
    root = Path(tmp)
    for directory, label in [("prior", "old"), ("staged", "candidate")]:
        pair = root / directory
        pair.mkdir()
        (pair / "report.txt").write_bytes((label + "\n").encode())
        (pair / "report.json").write_bytes(('{"id":"' + label + '"}\n').encode())

    history = ["prior"]
    occupied = root / "occupied"
    occupied.mkdir()
    marker = occupied / "foreign"
    marker.write_bytes(b"reserved\n")
    original_dir = occupied.lstat()
    original_marker = marker.lstat()

    for name, status, expected_history in [
        ("occupied", errno.EEXIST, ["prior"]),
        ("fresh", 0, ["prior", "fresh"]),
    ]:
        assert publish(root, name, history) == status
        assert history == expected_history
        assert contents(root / "prior") == {
            "report.txt": b"old\n", "report.json": b'{"id":"old"}\n',
        }
        assert os.path.samestat(occupied.lstat(), original_dir)
        assert os.path.samestat(marker.lstat(), original_marker)
        assert contents(occupied) == {"foreign": b"reserved\n"}
        if name == "occupied":
            assert set(p.name for p in root.iterdir()) == {"occupied", "prior", "staged"}
            print("synthetic PASS: occupied generation rejected; prior and marker intact")
        else:
            assert os.readlink(root / "fresh") == "staged"
            assert contents(root / history[-1]) == {
                "report.txt": b"candidate\n", "report.json": b'{"id":"candidate"}\n',
            }
            print("synthetic PASS: fresh generation accepted with both candidate files")
PY
```

A successful reproduction prints both named PASS lines and exits zero. This design covers the local namespace decision for one writer. Crash durability, recovery, and integration with a production reader or renderer are outside its scope.
