VULN        := golang.org/x/vuln/cmd/govulncheck@v1.9.0
COMPOSE     := docker compose run --rm -T
INSTALL_DIR ?= $(HOME)/.local/bin

.PHONY: test lint vuln check install volume
test: volume
	$(COMPOSE) go go test -count=1 ./...

lint: volume
	$(COMPOSE) lint golangci-lint run ./...

vuln: volume
	$(COMPOSE) go go run $(VULN) ./...

check: lint vuln test

# Builds todd in Docker and installs it for the Claude plugin hooks.
# The binary streams out via stdout, so no root-owned file lands in the tree.
install: volume
	mkdir -p $(INSTALL_DIR)
	$(COMPOSE) go sh -c 'go build -buildvcs=false -o /tmp/todd ./cmd/todd && cat /tmp/todd' > $(INSTALL_DIR)/todd.new
	chmod 755 $(INSTALL_DIR)/todd.new
	mv $(INSTALL_DIR)/todd.new $(INSTALL_DIR)/todd

volume:
	@docker volume create todd-go >/dev/null
