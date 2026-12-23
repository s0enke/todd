export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
# the debt list is the files of step 97's findings (the linter's JSON, Pos.Filename), nothing typed by hand
python3 - <<'PY'
import json
d=json.load(open('.poc/.poc/97.json'))
files=sorted({i['Pos']['Filename'].replace('../','') for i in d['Issues']})
lines=''.join('            - "!**/%s"\n' % f for f in files)
p='.golangci.yml'
s=open(p).read()
a='            # DEBT-START (files that touch the file system today)\n'
b='            # DEBT-END\n'
i,j=s.index(a),s.index(b)
s=s[:i]+'            # Debt: the %d files that did so when the rule came. A file leaves\n            # the list when it asks a port; none is added.\n' % len(files)+lines+s[j+len(b):]
open(p,'w').write(s)
print(len(files),'files')
PY
