export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
cat >> internal/base/kept.go <<'GO'

// MapsFor builds the port to the coverage maps a run with c asks.
var MapsFor = runner.Maps
GO
