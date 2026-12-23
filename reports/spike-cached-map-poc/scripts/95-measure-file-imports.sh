export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# which packages' production code imports the file system (os, os/exec, io/fs) or the cache directory package
go list -f '{{.ImportPath}}|{{join .Imports " "}}' ./... | while IFS='|' read -r p imps; do
  hit=""; for i in $imps; do case "$i" in os|os/exec|io/fs|io/ioutil|github.com/s0enke/todd/internal/cachedir|github.com/s0enke/todd/internal/runport/cached) hit="$hit ${i##github.com/s0enke/todd/internal/}";; esac; done
  echo "${p#github.com/s0enke/todd/}:$hit"
done
