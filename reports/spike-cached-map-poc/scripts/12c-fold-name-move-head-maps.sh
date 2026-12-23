export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf folds the three equal copies into one (ex + rm), names both, moves them into the layer.
# The target package exists: rf takes its full import path (a relative path says "exists but not loaded").
cd internal/check && rf 'ex {
  var a, b string
  newFunction2(a, b) -> newFunction3(a, b)
  newFunction(a, b) -> newFunction3(a, b)
}
rm newFunction2 newFunction
mv newFunction3 CopyHead
mv newFunction1 HeadAsLatest
mv CopyHead HeadAsLatest github.com/s0enke/todd/internal/runport/cached' || exit 1
cd /w && go build ./... && go vet ./internal/check ./internal/runport/... && echo OK
ls -ln internal/runport/cached; grep -n -E "cached\.|covcache\." internal/check/check.go
