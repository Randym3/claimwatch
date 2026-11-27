.PHONY: help build test vet fmt-check race demo-offline clean

GO ?= go
BIN := bin/claimwatch

help: ## Show targets
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-14s %s\n", $$1, $$2}'

build: ## Build ./bin/claimwatch
	$(GO) build -trimpath -o $(BIN) ./cmd/claimwatch

test: fmt-check vet ## Format check, vet and all tests (offline, no network)
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt-check:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

race: ## Tests with the race detector
	$(GO) test -race ./...

demo-offline: build ## Offline demo on fictional fixtures (temp data dir)
	@d=$$(mktemp -d); export CLAIMWATCH_DATA=$$d; \
	./$(BIN) init --demo && \
	./$(BIN) diff --from fx-base --to fx-cand --examples 2 && \
	./$(BIN) simulate --set fictional-demo --baseline fx-base --candidate fx-cand --examples 2 && \
	echo "offline demo data dir: $$d"

clean:
	rm -rf bin
