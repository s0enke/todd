export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
d=/go/pkg/mod/rsc.io/rf@v0.0.0-20260710193434-85dbf8d53aee; ls $d | tr '\n' ' '; echo
grep -rn -i "\.go\b" $d/doc.go $d/README* 2>/dev/null | grep -i "mv\|move\|file" | cut -c1-220 | head -20
grep -n -B2 -A22 "^// mv\|mv old\.\.\. new\|The mv command" $d/doc.go $d/refactor/*.go 2>/dev/null | cut -c1-200 | head -70
