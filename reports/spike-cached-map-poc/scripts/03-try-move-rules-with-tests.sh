export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# Try: the rules move with the 17 tests of package runner that call them.
cd internal/runner && rf 'mv putResults PutResults
mv CoverageRun CoverageMap UnitsMap TestCoverageMapCache TestCoverageMapDropsRenamedDataSet TestCoverageMapFollowsMovedLines TestCoverageMapForgetsGoneTest TestCoverageMapLineCountsCauses TestCoverageMapLineCountsChangedConsts TestCoverageMapLineCountsConversions TestCoverageMapLogsItsRun TestCoverageMapTimedOutIsProblem TestCoverageMapUnparsedFile TestCoverageMapWholePackageDropsGoneDataSets TestCoverageMapWithoutShadowCopy TestCoverageRunLogsItsFailures TestCoverageRunReadsTheNearestMap TestCoverageRunRunsGivenUnits TestCoverageRunStoresItsResults TestCoverageRunToolchain  ../runport/cached'
echo "rf rc=$?"
