export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='.golangci.yml'
s=open(p).read()
a="    - depguard\n"
assert s.count(a)==1
s=s.replace(a,a+"    - forbidigo\n")
b="  settings:\n    depguard:\n"
assert s.count(b)==1
s=s.replace(b,"""  settings:
    # The core walks no directory and resolves no path on disk: path/filepath's
    # pure functions (Join, Base, Rel) stay, its disk functions are an
    # adapter's (#1592, #1060). Type-checked, so an import alias changes nothing.
    forbidigo:
      analyze-types: true
      forbid:
        - pattern: ^filepath\\.(Walk|WalkDir|Glob|EvalSymlinks|Abs)$
          pkg: ^path/filepath$
          msg: the core touches no disk; ask a port
    depguard:
""")
c="issues:\n  new-from-merge-base"
assert s.count(c)==1
s=s.replace(c,"""  exclusions:
    rules:
      # forbidigo's rule is the core's: adapters, the wiring, cmd and tests are exempt.
      - path: (_test\\.go$|internal/(lang|testrun|vcs|git|runner|runwire|cachedir|fixture|corpus)/|cmd/)
        linters:
          - forbidigo
"""+c)
open(p,'w').write(s)
PY
git diff --stat | tail -1
