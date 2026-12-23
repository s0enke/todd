export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
grep -v "new-from-merge-base" .golangci.yml | grep -v "^issues:" > golangci-all.tmp.yml
echo "== with the debt list:"
golangci-lint run -c golangci-all.tmp.yml --enable-only depguard --max-issues-per-linter 0 --max-same-issues 0 ./...; echo "rc=$?"
echo "== probes: a clean core package reads a file and names the adapter; its test names the adapter; a debt-free new file in a debt package"
cat > internal/added/zzprobe.go <<'GO'
package added

import (
	"os"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/runport/cached"
	"github.com/s0enke/todd/internal/runport/fake"
)

var _, _, _, _ = os.Getenv, cached.Files{}, fake.Maps{}, cachedir.Path
GO
cat > internal/added/zzprobe_test.go <<'GO'
package added

import (
	"os"

	"github.com/s0enke/todd/internal/runport/cached"
	"github.com/s0enke/todd/internal/runport/fake"
)

var _, _, _ = os.Getenv, cached.Files{}, fake.Maps{}
GO
printf 'package base\n\nimport "os"\n\nvar _ = os.Getenv\n' > internal/base/zzprobe.go
golangci-lint run -c golangci-all.tmp.yml --enable-only depguard --max-issues-per-linter 0 --max-same-issues 0 --output.json.path probes.tmp.json ./...; echo "rc=$?"
rm -f internal/added/zzprobe.go internal/added/zzprobe_test.go internal/base/zzprobe.go golangci-all.tmp.yml
