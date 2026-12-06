"""Prints one row per edit: todd's rule answers next to the linker's."""
import json, os, sys
L = sys.argv[1]
short = lambda p: p.replace("github.com/s0enke/todd/", "").replace("github.com/s0enke/todd", "(root)")
for cat in sys.argv[2:]:
    for line in os.popen(f"python3 -I {cat} list").read().splitlines():
        name, rule, f, syms = (line.split("\t") + [""])[:4]
        o = os.path.join(L, "out", name)
        if not os.path.exists(os.path.join(o, "link.json")):
            continue  # not run
        t = json.load(open(os.path.join(o, "todd.json")))
        k = json.load(open(os.path.join(o, "link.json")))
        cov = []
        if t.get("Whole"): cov.append("whole=" + ",".join(map(short, t["Whole"])))
        if t.get("Dirs"): cov.append("by_dir=" + ",".join(t["Dirs"]))
        if t.get("ChangedBlocks"): cov.append("by_func=%d" % len(t["ChangedBlocks"]))
        if t.get("Tests"): cov.append("by_test=" + ",".join(x[1] for x in t["Tests"]))
        if t.get("Fallback"): cov.append("Fallback=" + ",".join(map(short, t["Fallback"])))
        if t.get("RebuildAll"): cov.append("rebuild-all")
        if t.get("ImportsChanged"): cov.append("imports-changed")
        if t.get("TestsInPackage"): cov.append("Reached(naming)=%s/%d" % ("whole" if t.get("ReachedWhole") else len(t.get("Reached") or []), t["TestsInPackage"]))
        flip = t.get("Flip") or ""
        ch = k.get("changed") or []
        symtxt = []
        for key, v in k.items():
            if key.startswith("sym "):
                symtxt.append("%s: %s->%s" % (key[4:], len(v["before"] or []), len(v["after"] or [])))
        tests = open(os.path.join(o, "tests.txt")).read().split("tests:")[1].strip() if os.path.exists(os.path.join(o, "tests.txt")) else ""
        print(" | ".join([name, rule, t["Verdict"] + (" flip=%s" % json.dumps(flip) if flip else ""), "; ".join(cov) or "-",
                          "%d changed: %s" % (len(ch), ",".join(map(short, ch[:4])) + ("…" if len(ch) > 4 else "")),
                          "; ".join(symtxt) or "-", "errors=%s" % k.get("errors") if k.get("errors") else "", tests]))
