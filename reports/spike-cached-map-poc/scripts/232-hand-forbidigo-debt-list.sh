export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='.golangci.yml'
s=open(p).read()
a="        linters:\n          - forbidigo\nissues:"
assert s.count(a)==1
s=s.replace(a,"""        linters:
          - forbidigo
      # Debt: core files that still walk the disk themselves. Shorten only.
      - path: internal/(base/since|outcomes/outcomes)\\.go$
        linters:
          - forbidigo
issues:""")
open(p,'w').write(s)
PY
