GO_IMAGE   := golang:1.24-bookworm
LINT_IMAGE := golangci/golangci-lint:v2.15.0
VULN       := golang.org/x/vuln/cmd/govulncheck@v1.9.0
RUN        := docker run --rm -e GOTOOLCHAIN=auto -e GOCACHE=/go/cache \
              -v $(CURDIR):/w -v todd-go:/go -w /w
DOCKER     := $(RUN) $(GO_IMAGE)

.PHONY: test lint vuln check
test:
	$(DOCKER) go test -count=1 ./...

lint:
	$(RUN) $(LINT_IMAGE) golangci-lint run ./...

vuln:
	$(DOCKER) go run $(VULN) ./...

check: lint vuln test
