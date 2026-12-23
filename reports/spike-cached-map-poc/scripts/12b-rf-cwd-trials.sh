export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# which cwd loads both check and the existing target package? -diff writes nothing.
ls *.go 2>/dev/null | head -3
echo "== from repo root, qualified name"; rf -diff 'mv internal/check.newFunction1 internal/runport/cached' 2>&1 | head -8
echo "== from internal/check, full import path"; (cd internal/check && rf -diff 'mv newFunction1 github.com/s0enke/todd/internal/runport/cached' 2>&1 | head -8)
echo "== from internal/runport/cached, qualified name"; (cd internal/runport/cached && rf -diff 'mv ../../check.newFunction1 .' 2>&1 | head -8)
echo "== from internal, qualified names"; (cd internal && rf -diff 'mv ./check.newFunction1 ./runport/cached' 2>&1 | head -8)
