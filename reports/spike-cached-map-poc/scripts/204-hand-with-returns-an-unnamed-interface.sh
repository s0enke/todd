export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/base/kept.go'
s=open(p).read()
a="	With(v vcs.VCS) MapsBuilder\n"
b="	With(v vcs.VCS) interface {\n		For(l lang.Language, c runner.Config) testrun.Maps\n	}\n"
assert a in s; open(p,'w').write(s.replace(a,b))
p='internal/runwire/broker.go'
s=open(p).read()
a="func (b Broker) With(v vcs.VCS) Broker { return Broker{v} }"
b="func (b Broker) With(v vcs.VCS) interface {\n	For(l lang.Language, c runner.Config) testrun.Maps\n} {\n	return Broker{v}\n}"
assert a in s; open(p,'w').write(s.replace(a,b))
PY
