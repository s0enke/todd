"""Q90 exception: remove a non-removable declaration (a method on a test type).
Base tree: edits/t-method-old (the tree with Zzunused); the edit takes it out again."""

import re, sys, os

M = "internal/mutation/resolve_test.go"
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
        out, n = re.subn(r"\n(?://[^\n]*\n)*func " + name + r"\(.*?\n}\n", "\n", s, count=1, flags=re.S)  # with its doc comment
        assert n == 1
        return out
    return f
def new_file(text):
    return lambda s: text

E = [
 ("t-remove-method", "Q90 exception (method)", M, sub("\nfunc (resolving) Zzunused() int { return 1 }\n", ""), ["resolving.Zzunused"]),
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
