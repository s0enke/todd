export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
echo "testrun imports: $(go list -f '{{join .Imports " "}}' ./internal/testrun | tr ' ' '\n' | grep s0enke | sed 's#.*/internal/##' | tr '\n' ' ')"
echo "runner deps on testrun: $(go list -deps ./internal/runner | grep -c 'internal/testrun')"
echo "runner imports (todd): $(go list -f '{{join .Imports " "}}' ./internal/runner | tr ' ' '\n' | grep s0enke | sed 's#.*/internal/##' | tr '\n' ' ')"
echo "vcs port imports (todd): $(go list -f '{{join .Imports " "}}' ./internal/vcs | tr ' ' '\n' | grep -c s0enke)"
