export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
# steps 117 and 118 gave five parameters for one port (one per package variable): back to the tree of step 115
git checkout b5f8cba136ffffffffffffffffffffffffffffffff -- . 2>/dev/null || git checkout $(grep "^115-" ../out/steps.tsv | cut -f4) -- .
