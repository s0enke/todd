export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/base/kept.go'
s=open(p).read()
a="""	// With is the broker for vcs: an expand step, until the broker holds
	// its VCS itself.
	With(v vcs.VCS) interface {
		For(l lang.Language, c runner.Config) testrun.Maps
	}
"""
assert a in s; s=s.replace(a,""); s=s.replace('\t"github.com/s0enke/todd/internal/vcs"\n','')
open(p,'w').write(s)
p='internal/runwire/broker.go'
s=open(p).read()
i=s.index("// With is b for v."); j=s.index("// For is the wired")
open(p,'w').write(s[:i]+s[j:])
PY
