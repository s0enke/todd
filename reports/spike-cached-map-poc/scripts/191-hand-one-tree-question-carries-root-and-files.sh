export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
import re,glob
p='internal/testrun/maps.go'; s=open(p).read()
a='''// Tree is a project's tree: Root with Files set.
type Tree struct {
	Root  string
	Files map[string]string
}

'''
assert a in s; s=s.replace(a,'')
b='''type MapQ struct {
	Tree
'''
assert b in s; s=s.replace(b,'''type MapQ struct {
	Root  string            // the project's root
	Files map[string]string // files set over the root's
''')
open(p,'w').write(s)
n=0
for f in glob.glob('internal/testrun/**/*.go',recursive=True)+glob.glob('internal/runwire/*.go'):
    s=open(f).read(); o=s
    s=re.sub(r'Tree: (?:testrun\.)?Tree\{([^{}]*)\}',r'\1',s)
    s=s.replace('testrun.MapQ{Tree: q.Tree, Only: only}','testrun.MapQ{Root: q.Root, Files: q.Files, Only: only}')
    s=s.replace('testrun.Tree)','testrun.MapQ)').replace('c.Scan(q.Tree)','c.Scan(q)').replace('Copies.Of(q.Tree)','Copies.Of(q)')
    if s!=o: open(f,'w').write(s); n+=1
print('files',n)
PY
grep -rnE "testrun\.Tree\b|q\.Tree\b" --include=*.go internal | wc -l
