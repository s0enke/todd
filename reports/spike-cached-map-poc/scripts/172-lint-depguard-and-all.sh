export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; golangci-lint run --output.json.path /w/.poc/172.json ./... >/dev/null 2>&1; echo "rc=$?"
python3 - <<'PY' 2>/dev/null || jq -r '.Issues[] | "\(.FromLinter)\t\(.Pos.Filename):\(.Pos.Line)\t\(.Text[0:90])"' /w/.poc/172.json
PY
jq -r '.Issues[] | "\(.FromLinter)\t\(.Pos.Filename):\(.Pos.Line)\t\(.Text[0:90])"' /w/.poc/172.json
