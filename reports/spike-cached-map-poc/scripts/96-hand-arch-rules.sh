export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='.golangci.yml'
s=open(p).read()
new='''        # Run ports (#1592, Q137): internal/runport holds the ports; each
        # package under it is an adapter (runport/cached) or the tests' fakes
        # (runport/fake). Production code names neither: it asks the port.
        # Only the wiring does (internal/runner today; cmd/todd, #1598).
        run-wiring:
          files:
            - $all
            - "!**/cmd/todd/**"
            - "!**/internal/runport/*/**"
            - "!**/internal/runner/**"
            - "!$test"
          deny:
            - pkg: github.com/s0enke/todd/internal/runport/
              desc: only the wiring names an adapter of a run port; ask the port (internal/runport)
        # A test of the core sets up the fakes, not the caching adapter.
        run-fakes:
          files:
            - $test
            - "!**/internal/runport/**"
            - "!**/internal/runner/**"
          deny:
            - pkg: github.com/s0enke/todd/internal/runport/cached
              desc: a test of the core sets up the fakes (internal/runport/fake)
        # The core reads and writes no file: it asks a port. Core is every
        # package under internal/ that is no adapter and no test kit.
        core-files:
          files:
            - "**/internal/**"
            - "!$test"
            - "!**/internal/lang/*/**"
            - "!**/internal/runport/*/**"
            - "!**/internal/vcs/*/**"
            - "!**/internal/git/**"
            - "!**/internal/runner/**"
            - "!**/internal/cachedir/**"
            - "!**/internal/fixture/**"
            - "!**/internal/corpus/**"
            # DEBT-START (files that touch the file system today)
            # DEBT-END
          deny:
            - pkg: os
              desc: the core reads and writes no file; ask a port
            - pkg: io/fs
              desc: the core reads and writes no file; ask a port
            - pkg: io/ioutil
              desc: the core reads and writes no file; ask a port
            - pkg: github.com/s0enke/todd/internal/cachedir
              desc: the core keeps nothing in the cache directory itself; ask a port
'''
anchor='''              desc: only cmd/todd wires an adapter
'''
assert anchor in s
s=s.replace(anchor, anchor+new)
open(p,'w').write(s)
PY
