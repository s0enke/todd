export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
git rm -rq --cached . && git clean -fdq -e .poc && git read-tree 392a736055 && git checkout-index -fa
