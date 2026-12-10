.DEFAULT_GOAL := build

APP := clearmind
CMD := ./cmd/clearmind
FLAGS := -trimpath -buildvcs=false
LDFLAGS := -s -w

# Output names match Formula/clearmind.rb.
# If you rename these, update the formula URLs and sha256 in the same commit.
MAC_ARM64_BIN   := dist/$(APP)-darwin-arm64
LINUX_AMD64_BIN := dist/$(APP)-linux-amd64
WIN_AMD64_BIN   := dist/$(APP).exe

# $(1)=GOOS $(2)=GOARCH $(3)=output
BUILD = GOOS=$(1) GOARCH=$(2) CGO_ENABLED=0 go build $(FLAGS) -ldflags="$(LDFLAGS)" -o $(3) $(CMD)

.PHONY: dev build build-mac build-linux build-win release debug-headless debug-client clean

build: build-mac build-linux

dev:
	DEBUG=1 gow run $(CMD)

build-mac: | dist
	$(call BUILD,darwin,arm64,$(MAC_ARM64_BIN))

build-linux: | dist
	$(call BUILD,linux,amd64,$(LINUX_AMD64_BIN))

build-win: | dist
	$(call BUILD,windows,amd64,$(WIN_AMD64_BIN))

release:
	$(MAKE) clean
	$(MAKE) build
	@echo ""
	@echo "SHA256 for Formula/clearmind.rb:"
	@if command -v sha256sum >/dev/null 2>&1; then \
		sha256sum $(MAC_ARM64_BIN) $(LINUX_AMD64_BIN); \
	else \
		shasum -a 256 $(MAC_ARM64_BIN) $(LINUX_AMD64_BIN); \
	fi

debug-headless:
	dlv debug --headless --api-version=2 --listen=localhost:4300 $(CMD)

debug-client:
	dlv connect localhost:4300

clean:
	rm -rf dist

dist:
	@mkdir -p dist
