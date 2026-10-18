"""Compare cosmic-ray results per scenario with expected.json."""
import json, subprocess
from pathlib import Path

expected = json.load(open("expected.json"))
dump = subprocess.run([".venv/bin/cosmic-ray", "dump", "session.sqlite"], capture_output=True, text=True).stdout
bad: dict[str, list[str]] = {}
total: dict[str, int] = {}
for line in dump.splitlines():
    job, result = json.loads(line)
    for m in job["mutations"]:
        name = Path(m["module_path"]).stem
        total[name] = total.get(name, 0) + 1
        if result and result["test_outcome"] == "survived":
            bad.setdefault(name, []).append(f'{m["operator_name"].split("/")[-1]}@L{m["start_pos"][0]}')
ok = 0
for name, e in expected.items():
    got = "block" if bad.get(name) else "allow"
    ok += got == e["want"]
    print(f"{'PASS' if got == e['want'] else 'FAIL'}  {name:25} want={e['want']} got={got} mutants={total.get(name, 0)} bad={len(bad.get(name, []))} {', '.join(bad.get(name, [])[:4])}")
print(f"\n{ok}/{len(expected)} scenarios match")
