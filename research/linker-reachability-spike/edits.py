"""Edit catalogue for the linker-reachability spike.

python3 -I edits.py list            -> one "name<TAB>rule<TAB>file<TAB>syms" line per edit
python3 -I edits.py apply NAME ROOT -> applies edit NAME to the tree at ROOT
"""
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
 # name, rule, file, change, symbols to look for (substrings)
 ("t-comment-mid", "Q85", M, before("// resolving is a toy", "// spike comment\n\n"), []),
 ("t-helper-mid", "Q112", M, before("// resolving is a toy", "func spikeHelper() int { return 1 }\n\n"), ["mutation.spikeHelper"]),
 ("t-helper-end", "Q112", M, append("\nfunc spikeHelper() int { return 1 }\n"), ["mutation.spikeHelper"]),
 ("t-const-type-end", "Q112", M, append("\nconst spikeK = 3\n\ntype spikeT struct{ n int }\n"), ["mutation.spikeT"]),
 ("t-var-init", "Q112/Q95 var", M, append("\nvar spikeV = spikeVal()\n\nfunc spikeVal() int { return len(os.Args) }\n"), ["mutation.spikeV", "mutation.spikeVal"]),
 ("t-init", "Q95 init", M, append("\nfunc init() { _ = spikeInit() }\n\nfunc spikeInit() int { return len(os.Args) }\n"), ["mutation.spikeInit"]),
 ("t-example", "Q112 Example", M, append("\nfunc Example_spike() {\n\t// Output:\n}\n"), ["mutation.Example_spike"]),
 ("t-fuzz", "Q112 Fuzz", M, append("\nfunc FuzzSpike(f *testing.F) { f.Fuzz(func(t *testing.T, b []byte) {}) }\n"), ["mutation.FuzzSpike"]),
 ("t-method-old", "#1053/Q113", M, append("\nfunc (resolving) Zzunused() int { return 1 }\n"), ["resolving.Zzunused"]),
 ("t-alias-method", "Q112 alias/#675", M, append("\ntype spikeAlias = resolving\n\nfunc (spikeAlias) Zzalias() int { return 1 }\n"), ["resolving.Zzalias"]),
 ("t-method-String", "Q113 flip", M, append("\nfunc (resolving) String() string { return \"spike\" }\n"), ["resolving.String"]),
 ("t-new-test", "Q58", M, append("\nfunc TestSpikeNew(t *testing.T) {}\n"), ["mutation.TestSpikeNew"]),
 ("t-delete-test", "Q90", JT, drop_func("TestListedExactlyMax"), ["judge.TestListedExactlyMax"]),
 ("t-newfile-import", "Q95 new import", "internal/judge/spike_test.go",
   new_file('package judge\n\nimport (\n\t"encoding/xml"\n\t"testing"\n)\n\nfunc TestSpikeXML(t *testing.T) { _, _ = xml.Marshal(1) }\n'),
   ["judge.TestSpikeXML", "encoding/xml.Marshal"]),
 ("t-blank-import", "Q95 blank import", "internal/judge/spikeblank_test.go", new_file('package judge\n\nimport _ "expvar"\n'), ["expvar.init"]),
 ("t-helper-body", "#1056 dirty per use", M, sub("func reportIDs(b []byte, s string) []string {\n", "func reportIDs(b []byte, s string) []string {\n\t_ = len(s)\n"), ["mutation.reportIDs"]),
 ("p-noinline", "Q85 (directive)", J, sub("}\n\nfunc Allow(", "}\n//go:noinline\nfunc Allow("), []),
 ("p-method-String", "Q66/#1051 flip", J, append("\nfunc (v Verdict) String() string { return v.Verdict + \"/\" + v.Cause }\n"), ["judge.Verdict.String"]),
 ("p-alias-method", "Q66/#1051 alias", J, append("\ntype spikeVerdict = Verdict\n\nfunc (spikeVerdict) Zzalias() int { return 1 }\n"), ["judge.Verdict.Zzalias"]),
 ("p-cmd-main", "#194/#128 child process", "cmd/todd/main.go", sub("usage: todd hook pre|post|stop", "usage: todd hook pre|post|stop|x"), []),
 ("p-unused-end", "#1051", J, append("\nfunc spikeUnused() int { return 1 }\n"), ["judge.spikeUnused"]),
 ("p-unused-exported-mid", "#1051", J, before("func Allow(", "func SpikeExported() int { return 1 }\n\n"), ["judge.SpikeExported"]),
 ("p-comment-mid", "Q85", J, before("func Allow(", "// spike\n"), []),
 ("p-body", "by_func", "internal/judge/transition.go", sub('" more"', '" more."'), ["judge.failedNames"]),
 ("p-const", "Fallback/by_dir, standing", "internal/judge/judge.go", sub("const MaxListed = 10", "const MaxListed = 11"), []),
 ("p-var-init", "Fallback/by_dir, standing", "internal/runner/exec.go", sub('"the check was cancelled: its client is gone"', '"the check was cancelled: its client went away"'), ["runner.ErrCancelled"]),
 ("p-tag", "Fallback/by_dir", J, sub('`json:"cause"`', '`json:"cause2"`'), []),
 ("p-field", "Fallback/by_dir", J, sub("\tCause   string `json:\"cause\"`\n", "\tCause   string `json:\"cause\"`\n\tSpike   int    `json:\"spike,omitempty\"`\n"), []),
 ("p-method-old", "Q66/#1051 method", J, append("\nfunc (v Verdict) Zzspike() int { return 1 }\n"), ["judge.Verdict.Zzspike"]),
 ("p-newfile-method", "Q66 new file", "internal/judge/spike.go", new_file("package judge\n\nfunc (v Verdict) Zzspike2() int { return 2 }\n"), ["judge.Verdict.Zzspike2"]),
 ("p-embed", "#920 embed", "internal/lang/php/parse.php", append("// spike\n"), []),
 ("p-buildtag-file", "build tags", "internal/judge/spiketag.go", new_file("//go:build spike\n\npackage judge\n\nfunc spikeTagged() int { return 1 }\n"), ["judge.spikeTagged"]),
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
