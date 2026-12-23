export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo && sed -i 's/lang.Unit{Name: "TestGreen"}, lang.Unit{Name: "TestRed", Failed: true}/lang.Unit{Test: "TestGreen"}, lang.Unit{Test: "TestRed", Failed: true}/; s/now.Units\[0\].Name != "TestGreen"/now.Units[0].Test != "TestGreen"/' internal/refactor/passingnow_test.go
