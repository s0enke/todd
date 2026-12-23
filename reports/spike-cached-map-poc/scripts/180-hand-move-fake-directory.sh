export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
git mv internal/testrun/fake internal/testrun/testruntest
sed -i 's#testrun/fake#testrun/testruntest#g' .golangci.yml
grep -n "testrun" .golangci.yml | cut -c1-140
