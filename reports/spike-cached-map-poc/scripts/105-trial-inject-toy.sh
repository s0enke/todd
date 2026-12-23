export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# trials (diff only): rf inject from a caller of Map; then the doc's own example in a toy module
cd /w/internal/base
echo "== inject Kept RemovalEndedRun"; rf -diff "inject Kept RemovalEndedRun" > /w/.poc/105.diff 2>&1; echo "rc=$? lines=$(wc -l < /w/.poc/105.diff)"; head -5 /w/.poc/105.diff
mkdir -p /tmp/toy && cd /tmp/toy && cat > go.mod <<'M'
module toy

go 1.27
M
cat > main.go <<'G'
package main

var Global int

func F() { G() }
func G() { println(Global) }
func main() { F() }
G
echo "== toy: inject Global F"; rf -diff 'inject Global F' 2>&1 | head -30; echo "rc=$?"
echo "== toy: inject Global G"; rf -diff 'inject Global G' 2>&1 | head -30
