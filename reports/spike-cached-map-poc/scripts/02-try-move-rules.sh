export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# Try: the map rules (CoverageRun and its two short forms) move above runner.
cd internal/runner && rf 'mv putResults PutResults
mv CoverageRun CoverageMap UnitsMap ../runport/cached'
echo "rf rc=$?"
