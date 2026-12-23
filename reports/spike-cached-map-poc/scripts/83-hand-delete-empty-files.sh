export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
# files rf left with a package line only
for f in internal/runport/cached/*.go internal/staleness/*.go; do
  if [ "$(grep -cvE '^\s*$|^package |^//' "$f")" = 0 ]; then git rm -q -f "$f" && echo "deleted $f"; fi
done | wc -l
ls internal/runport/cached internal/staleness | head -80
