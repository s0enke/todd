"""Edit catalogue for the linker-reachability spike.

python3 -I edits.py list            -> one "name<TAB>rule<TAB>file<TAB>syms" line per edit
python3 -I edits.py apply NAME ROOT -> applies edit NAME to the tree at ROOT
"""
import re, sys, os

P = "p/p_test.go"
ST = "s/s_test.go"
J = "internal/judge/judge.go"
JT = "internal/judge/judge_test.go"

def append(text):
    return lambda s: s + text
def before(anchor, text):
    return lambda s: s.replace(anchor, text + anchor, 1)
def sub(old, new):
    def f(s):
        assert old in s, old
        return s.replace(old, new, 1)
    return f
def drop_func(name):
    def f(s):
        out, n = re.subn(r"\nfunc " + name + r"\(.*?\n}\n", "\n", s, count=1, flags=re.S)
        assert n == 1
        return out
    return f
def new_file(text):
    return lambda s: text

E = [
 ("d-planned", "Q113 (NumMethod)", P, append("\nfunc (fake) Planned() int { return 1 }\n"), ["demo/p.fake.Planned"]),
 ("d-plan", "Q113 flip (called)", P, append("\nfunc (fake) Plan() int { return 1 }\n"), ["demo/p.fake.Plan"]),
 ("d-hook", "Q113 flip (assertion only)", P, append("\nfunc (fake) Hook() {}\n"), ["demo/p.fake.Hook"]),
 ("d-string", "Q113 flip (fmt)", P, append("\nfunc (fake) String() string { return \"s\" }\n"), ["demo/p.fake.String"]),
 ("d-unexported", "Q113", P, append("\nfunc (fake) planned() int { return 1 }\n"), ["demo/p.fake.planned"]),
 ("d-suite-testb", "#1074", ST, append("\nfunc (s *S) TestB() { s.Fail(\"b\") }\n"), ["demo/s.(*S).TestB"]),
 ("d-suite-helper", "#1074", ST, append("\nfunc (s *S) Helper2() int { return 1 }\n"), ["demo/s.(*S).Helper2"]),
]

if sys.argv[1] == "list":
    for name, rule, f, _, syms in E:
        print("\t".join([name, rule, f, " ".join(syms)]))
elif sys.argv[1] == "apply":
    name, root = sys.argv[2], sys.argv[3]
    for n, rule, f, change, syms in E:
        if n == name:
            p = os.path.join(root, f)
            s = open(p).read() if os.path.exists(p) else ""
            open(p, "w").write(change(s))
