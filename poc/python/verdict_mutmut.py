"""Compare mutmut results per scenario with expected.json."""
import json, re, subprocess, sys

out = subprocess.run([".venv/bin/mutmut", "results", "--all", "true"], capture_output=True, text=True).stdout
expected = json.load(open("expected.json"))
bad: dict[str, int] = {}
total: dict[str, int] = {}
for line in out.splitlines():
    m = re.match(r"\s*poc\.(\w+?)\.x_\w+__mutmut_\d+: (.+)", line)
    if not m:
        continue
    name, status = m.groups()
    total[name] = total.get(name, 0) + 1
    if status in ("survived", "no tests"):
        bad[name] = bad.get(name, 0) + 1
ok = 0
for name, e in expected.items():
    got = "block" if bad.get(name) else "allow"
    ok += got == e["want"]
    print(f"{'PASS' if got == e['want'] else 'FAIL'}  {name:25} want={e['want']} got={got} mutants={total.get(name, 0)} bad={bad.get(name, 0)}  ({e['why']})")
print(f"\n{ok}/{len(expected)} scenarios match")
