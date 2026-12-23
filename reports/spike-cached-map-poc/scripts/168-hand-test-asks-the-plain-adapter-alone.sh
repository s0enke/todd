export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
import re
p='internal/runwire/maptimeout_test.go'
s=open(p).read()
i=s.index('\t_, timedOut, problem := func()'); j=s.index('\tif !timedOut || problem == ""')
new='''	cp := &plain.Copies{VCS: git.Adapter{}, L: emptyOnTimeout{}}
	defer cp.Remove()
	a := plain.PlainMaps{L: emptyOnTimeout{}, C: c, Copies: cp}.Map(runport.MapQ{Tree: runport.Tree{Root: root}})
	timedOut, problem := a.TimedOut, a.Problem
'''
open(p,'w').write(s[:i]+new+s[j:])
PY
