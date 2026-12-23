export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf moves the 20 tests of the moved functions after them.
cd internal/covcache
rf 'mv TestCovering TestUnrun TestPlanFor TestPlanForEmbeddedLoneKiller TestRanBy TestReaching TestGreen TestFirstFailed TestCoveringTestsAnswerFails TestCoveringTestsIgnoredHasNoKey TestCoveringTestsKeysAnsweredLines TestCoveringTestsNamedTests TestCoveringTestsOwnUnitsAskNothing TestCoveringTests TestCoveringTestsWithoutAnswer TestCoveringTestsUnmappedTestsKeepTheKey TestCoveringTestsUnseenOwnAndStanding TestKept TestRanLines TestUnitIndex  github.com/s0enke/todd/internal/covermap' 2>&1 | head -40
cd /w; chown -R 1000:1000 internal
go build ./... && echo BUILD-OK; go vet ./internal/covcache ./internal/covermap && echo VET-OK
ls internal/covermap | tr '\n' ' '; echo
echo "covermap test imports:"; go list -f '{{join .TestImports " "}}' ./internal/covermap
echo "files left with only a package line:"; for f in internal/covcache/*.go; do [ "$(grep -c -v '^\s*$\|^//\|^package' $f)" = 0 ] && echo $f; done
echo "covcache tests still naming covermap:"; grep -l 'internal/covermap"' internal/covcache/*_test.go
