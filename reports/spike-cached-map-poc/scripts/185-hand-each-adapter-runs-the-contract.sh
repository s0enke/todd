export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
cat > internal/testrun/cached/store_test.go <<'GO'
package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The map store in files answers the contract of a map store, as the one
// in memory does (testruntest): a unit test on the fake says what Files does.
func TestFilesAnswerTheKeptMapsContract(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	testruntest.KeptMapsContract(t, Files{})
}
GO
cat > internal/testrun/testruntest/contract_test.go <<'GO'
package testruntest

import "testing"

func TestKeptMapsAnswerTheContract(t *testing.T) {
	KeptMapsContract(t, &KeptMaps{})
}
GO
python3 - <<'PY'
p='internal/testrun/testruntest/contract.go'
s=open(p).read()
a='func KeptMapsContract('
assert a in s
s=s.replace(a,'// KeptMapsContract is the contract of a map store: each adapter of\n// testrun.KeptMaps runs it in its own test and answers alike.\n'+a,1)
open(p,'w').write(s)
PY
