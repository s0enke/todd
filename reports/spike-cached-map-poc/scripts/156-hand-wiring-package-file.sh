export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
printf '// Package runwire builds the adapters behind the run ports.\npackage runwire\n' > internal/runwire/doc.go
