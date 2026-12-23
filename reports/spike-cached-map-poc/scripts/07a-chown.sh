export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# The container made internal/runport as root: give it to the host user.
chown -R 1000:1000 internal/runport && ls -ld internal/runport/cached
