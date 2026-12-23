export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# Hand: lang.UnitID is [2]string, not a struct.
sed -i 's|map\[lang.UnitID\]bool{{Package: "p", Test: "TestAdd"}: true}|map[lang.UnitID]bool{{"p", "TestAdd"}: true}|' internal/runport/cached/maprules_test.go
