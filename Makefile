VULN        := golang.org/x/vuln/cmd/govulncheck@v1.9.0
COMPOSE     := docker compose run --build --quiet-build --rm -T
INSTALL_DIR ?= $(HOME)/.local/bin

# go test with args $(1), in one shell. With GOTEST_JSON set (CI), its
# event stream goes to that file and only the failed tests' output to the
# log (cmd/failedtests, #937); stderr (build errors) stays in the log, and
# go test's exit code is the recipe's.
GOTEST = sh -c 'if [ -z "$$GOTEST_JSON" ]; then exec go test $(1); fi; while :; do echo tmp $$(df -B1 --output=used /tmp | tail -1); grep -E "^(anon|shmem) " /sys/fs/cgroup/memory.stat; sleep 1; done > /dev/shm/use & m=$$!; go test -json $(1) >> "$$GOTEST_JSON"; s=$$?; kill $$m; echo "MEASURE 2255, peaks of $$(grep -c ^tmp /dev/shm/use) samples, in bytes:"; for k in tmp anon shmem; do grep "^$$k " /dev/shm/use | sort -k2n | tail -1; done; echo memory.peak $$(cat /sys/fs/cgroup/memory.peak); df -h /tmp; go run ./cmd/failedtests < "$$GOTEST_JSON"; exit $$s'

.PHONY: test corpus corpus-php lint vuln refactor-tools mutants check install install-if-stale volume
# The packages make test runs; each of CI's two test jobs sets its own (#1546).
PKGS ?= ./...
test: volume
	$(COMPOSE) -e TODD_METRICS -e GOTEST_JSON go $(call GOTEST,-count=1 -timeout 30m $(PKGS))

# The scenario corpus alone; one scenario: RUN=go/amber/missing-function
corpus: volume
	$(COMPOSE) go go test -count=1 -v -run 'TestCorpus/$(RUN)' .

# PHP's entry-point test at root (TestCheckTreePicksPHP, Q100) and the PHP
# adapter's tagged packages (its contract suite in php/contract) in the php
# service: real PHP and Codeception. Not part of make test, which stays Go only;
# make check (CI) runs it (#767). COMPOSE builds the image first (#895).
corpus-php: volume
	$(COMPOSE) -e GOTEST_JSON php $(call GOTEST,-tags php -count=1 -v -run PHP .)
	$(COMPOSE) -e GOTEST_JSON php $(call GOTEST,-tags php -count=1 ./internal/lang/php/...)

# Git's common dir at its own path: in a worktree, .git points there, and
# the linter needs git for new-from-merge-base (#625).
GIT_COMMON  := $(abspath $(shell git rev-parse --git-common-dir))
lint: volume
	$(COMPOSE) -v $(GIT_COMMON):$(GIT_COMMON):ro lint golangci-lint run ./...

vuln: volume
	$(COMPOSE) go go run $(VULN) ./...

# The refactoring tools CLAUDE.md names are in the refactor image: the
# gopls and rf that PATH gives are the image's pins (go version -m reads
# the module version a Go binary was built from, #1652), and gopls runs
# and answers its version. Decoy gopls and rf over /go/bin stand for a
# volume's own: they fail the check unless the image's PATH puts its pins
# first (CI's volume is empty). CI runs it, so a broken
# pin or image shows in a PR, not at a builder's rename (#1630). rf's dry
# run of a rename changes a php-tagged and a census-tagged file with no
# flag from the caller: the service sets the tags (#1683).
refactor-tools: volume
	d=$$(mktemp -d) && touch $$d/gopls $$d/rf && chmod +x $$d/gopls $$d/rf && \
	$(COMPOSE) -v $$d:/go/bin:ro refactor sh -c 'pin() { p=$$(command -v $$1); v=$$(go version -m "$$p" | while read k m v x; do [ "$$k" = mod ] && echo "$$v"; done); [ "$$v" = "$$2" ] || { echo "$$1: $$p is $$v, the image pins $$2" >&2; return 1; }; }; pin gopls "$$GOPLS_VERSION" && pin rf "$$RF_VERSION" && gopls version'; \
	s=$$?; rm -rf $$d; exit $$s
	$(COMPOSE) -w /w/internal/lang/php refactor sh -c "rf -diff 'mv PHP PHPx' > /tmp/rf.diff && grep -q '^+++ new/internal/lang/php/fingerprint_test.go$$' /tmp/rf.diff"
	$(COMPOSE) -w /w/internal/lang/golang/passone refactor sh -c "rf -diff 'mv switchFile switchFileX' > /tmp/rf.diff && grep -q '^+++ new/internal/lang/golang/passone/census_test.go$$' /tmp/rf.diff"

# CI's second net behind the guard (#1556), not part of make check: it takes
# minutes per package. BASE is the commit or branch the change starts from.
mutants: volume
	COMPOSE='$(COMPOSE)' .github/mutants.sh

check: lint vuln test corpus-php refactor-tools

# Builds todd in Docker for the host (the container's OS and architecture
# may differ from the host's) and installs it for the Claude plugin hooks.
# The binary streams out via stdout, so no root-owned file lands in the tree.
HOST_OS     := $(shell uname -s | tr A-Z a-z)
HOST_ARCH   := $(subst aarch64,arm64,$(subst x86_64,amd64,$(shell uname -m)))
# todd for the remote hosts an exec prefix runs it on, installed as
# todd-<goos>-<goarch> next to todd (empty: none)
REMOTE_TARGETS ?=
# The guard's exec prefix: the words of TODD_EXEC before docker compose
# (a remote prefix and its host, or none). install builds the guard's image
# through it, once, so the guard's runs need no --build (#668). It builds
# the refactor image on the local host, where todd-refactor runs it with no
# --build, so a new pin or PATH reaches it after each merge (#1652).
GUARD_PREFIX ?= $(shell set -- $$TODD_EXEC; while [ -n "$$1" ] && [ "$$1" != docker ]; do printf '%s ' "$$1"; shift; done)
install: volume
	mkdir -p $(INSTALL_DIR)
	$(COMPOSE) -e GOOS=$(HOST_OS) -e GOARCH=$(HOST_ARCH) go sh -c 'go build -buildvcs=false -o /tmp/todd ./cmd/todd && cat /tmp/todd' > $(INSTALL_DIR)/todd.new
	chmod 755 $(INSTALL_DIR)/todd.new
	mv $(INSTALL_DIR)/todd.new $(INSTALL_DIR)/todd
	for t in $(REMOTE_TARGETS); do \
	  $(COMPOSE) -e GOOS=$${t%-*} -e GOARCH=$${t#*-} go sh -c 'go build -buildvcs=false -o /tmp/todd ./cmd/todd && cat /tmp/todd' > $(INSTALL_DIR)/todd-$$t.new && \
	  chmod 755 $(INSTALL_DIR)/todd-$$t.new && mv $(INSTALL_DIR)/todd-$$t.new $(INSTALL_DIR)/todd-$$t || exit 1; \
	done
	$(GUARD_PREFIX)docker compose build --quiet php
	docker compose build --quiet refactor

# install from main on GitHub, if $(INSTALL_DIR)/todd.rev doesn't hold main's
# commit yet (#1455). The builder runs it at session start: pullcord restarts
# it after each merge, and install's -buildvcs=false binary names no commit.
# It builds in a shallow clone of that commit, never in this one (a ticket
# branch), and writes todd.rev only after install succeeded. Compose runs
# under the fixed project todd-install: named after the mktemp directory, each
# install left its own network behind until Docker's address pools ran out
# (#1506).
install-if-stale:
	@set -e; \
	rev=$$(git ls-remote "$$(git remote get-url origin)" refs/heads/main | cut -f1); \
	[ -n "$$rev" ] || { echo "install-if-stale: no main on origin" >&2; exit 1; }; \
	short=$$(echo $$rev | cut -c1-8); \
	if [ "$$(cat $(INSTALL_DIR)/todd.rev 2>/dev/null)" = "$$rev" ]; then echo "todd up to date at $$short"; exit 0; fi; \
	tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	git -C "$$tmp" init -q; \
	git -C "$$tmp" fetch -q --depth 1 "$$(git remote get-url origin)" $$rev; \
	git -C "$$tmp" checkout -q FETCH_HEAD; \
	COMPOSE_PROJECT_NAME=todd-install $(MAKE) -C "$$tmp" install INSTALL_DIR=$(INSTALL_DIR); \
	echo $$rev > $(INSTALL_DIR)/todd.rev; \
	echo "installed todd $$short"

volume:
	@docker volume create todd-go >/dev/null
