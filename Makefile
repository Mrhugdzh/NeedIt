GO := go
PKG := ./...
LEDGER_TEST := ./tests/ledger/...

.PHONY: help tidy fmt vet test test-ledger test-v clean

help:
	@echo "NeedIt Make targets:"
	@echo "  make tidy         - go mod tidy"
	@echo "  make fmt          - go fmt ./..."
	@echo "  make vet          - go vet ./..."
	@echo "  make test         - go test ./..."
	@echo "  make test-ledger  - go test ./tests/ledger/..."
	@echo "  make test-v       - go test -v ./tests/ledger/..."
	@echo "  make clean        - go clean -testcache"

tidy:
	$(GO) mod tidy

fmt:
	$(GO) fmt $(PKG)

vet:
	$(GO) vet $(PKG)

test:
	$(GO) test $(PKG)

test-ledger:
	$(GO) test $(LEDGER_TEST)

test-v:
	$(GO) test -v $(LEDGER_TEST)

clean:
	$(GO) clean -testcache
