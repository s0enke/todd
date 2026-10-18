GO_IMAGE := golang:1.24-bookworm
DOCKER   := docker run --rm -e GOTOOLCHAIN=auto -e GOCACHE=/go/cache \
            -v $(CURDIR):/w -v todd-go:/go -w /w $(GO_IMAGE)

.PHONY: test
test:
	$(DOCKER) go test ./...
