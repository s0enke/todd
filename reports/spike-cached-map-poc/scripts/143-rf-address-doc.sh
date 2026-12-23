export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
d=/go/pkg/mod/rsc.io/rf@v0.0.0-20260710193434-85dbf8d53aee
sed -n 78,104p $d/doc.go; sed -n 340,368p $d/doc.go
grep -n "unknown package" -B12 $d/refactor/*.go | grep -v "^--$" | cut -c1-170 | head -50
