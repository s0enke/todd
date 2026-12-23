export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# trial (diff only): base asks its variable, then rf inject hands it to Map as a parameter
cd /w/internal/base
rf -diff 'ex . {
  import "github.com/s0enke/todd/internal/runner"
  runner.Kept() -> Kept
}
inject Kept Map' > /w/.poc/101.diff 2>&1; echo "rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /w/.poc/101.diff | head -20
echo "files: $(grep -c '^+++' /w/.poc/101.diff)"; grep '^+++' /w/.poc/101.diff | head -30
grep -h "^[-+].*Map(" /w/.poc/101.diff | sort | uniq -c | sort -rn | head -30
