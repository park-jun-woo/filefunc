# filefunc
VERSION := v0.3.1

# C#/Java/Rust parsing uses tree-sitter via cgo — CGO is required.
export CGO_ENABLED := 1

BINARY := filefunc
PKG    := ./cmd/filefunc

.PHONY: build install test validate version clean

build:
	go build -o $(BINARY) $(PKG)

install:
	go install $(PKG)

test:
	go test ./internal/... ./cmd/...

validate: build
	./$(BINARY) validate

version:
	@echo $(VERSION)

clean:
	rm -f $(BINARY)
