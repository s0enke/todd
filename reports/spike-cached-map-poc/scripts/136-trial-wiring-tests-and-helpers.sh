export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# diff only, in a loop: every name rf says the moved code needs from runner joins the move, with its methods
cd /w/internal/runner
names="Maps wiredMaps Kept CoverageRun CoverageMap UnitsMap copies passesStored plainMaps $(tr '\n' ' ' < /w/.poc/wire-tests.txt)"
withMethods() { for n in $1; do echo $n; grep -hoE "^func \(([a-z_]+ )?\*?$n\) [A-Za-z_]+" *.go | sed -E "s/^func \(([a-z_]+ )?\*?$n\) /$n./"; done | sort -u | tr '\n' ' '; }
for i in 1 2 3 4 5 6; do
  rf -diff "mv $(withMethods "$names") github.com/s0enke/todd/internal/runwire
" > /w/.poc/136.out 2>&1; rc=$?
  new=$(grep -oE "name [A-Za-z_]+ not exported by package runner" /w/.poc/136.out | awk '{print $2}' | sort -u | tr '\n' ' ')
  echo "round $i rc=$rc new: $new"
  [ -z "$new" ] && break
  names="$names $new"
done
echo "$names" > /w/.poc/wire-names.txt
grep -v '^[-+ @]\|^diff\|^index' /w/.poc/136.out | cut -c1-190 | head -50; echo "diff lines: $(wc -l < /w/.poc/136.out)"
