export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
rm internal/runner/mapsport.go
python3 - <<'PY'
p='.golangci.yml'; s=open(p).read()
a="""        # Only the wiring does (internal/runner today; cmd/todd, #1598).
        run-wiring:
          files:
            - $all
            - "!**/cmd/todd/**"
            - "!**/internal/runport/*/**"
            - "!**/internal/runner/**"
            - "!$test"
"""
b="""        # Only the wiring does (internal/runwire).
        run-wiring:
          files:
            - $all
            - "!**/cmd/todd/**"
            - "!**/internal/runport/*/**"
            - "!**/internal/runwire/**"
            - "!$test"
"""
assert a in s; s=s.replace(a,b)
a="""            - "!**/internal/runport/**"
            - "!**/internal/runner/**"
          deny:
            - pkg: github.com/s0enke/todd/internal/runport/cached
"""
b="""            - "!**/internal/runport/**"
            - "!**/internal/runwire/**"
          deny:
            - pkg: github.com/s0enke/todd/internal/runport/cached
"""
assert a in s; s=s.replace(a,b)
a="""        # The core reads and writes no file: it asks a port."""
b="""        # Only cmd/todd names the wiring: the core is handed its ports.
        run-locator:
          files:
            - $all
            - "!**/cmd/todd/**"
            - "!**/internal/runwire/**"
            - "!$test"
            # Debt (#1598): the 9 files that name the wiring as a locator or
            # call an old form. None is added.
            - "!**/internal/base/kept.go"
            - "!**/internal/base/mapfile.go"
            - "!**/internal/check/kept.go"
            - "!**/internal/mutation/kept.go"
            - "!**/internal/refactor/kept.go"
            - "!**/internal/result/aftergreen.go"
            - "!**/internal/result/kept.go"
            - "!**/internal/result/result.go"
            - "!**/internal/weakened/weakened.go"
          deny:
            - pkg: github.com/s0enke/todd/internal/runwire
              desc: only cmd/todd names the wiring; take the port as a parameter
"""+a
assert a in s; s=s.replace(a,b,1)
a="""            - "!**/internal/runner/**"
            - "!**/internal/cachedir/**"
"""
b="""            - "!**/internal/runner/**"
            - "!**/internal/runwire/**"
            - "!**/internal/cachedir/**"
"""
assert a in s; s=s.replace(a,b)
open(p,'w').write(s)
PY
