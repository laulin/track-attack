GO := $(if $(wildcard .local/go/bin/go),$(CURDIR)/.local/go/bin/go,go)
BUILD_DATE := $(shell date -u +%Y-%m-%d)
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_FLAGS := -X main.buildDate=$(BUILD_DATE) -X main.buildCommit=$(COMMIT)
export CGO_ENABLED := 0
export GOPATH := $(CURDIR)/.local/gopath
export GOCACHE := $(CURDIR)/.local/cache

.PHONY: build native windows linux-arm64 run check package
build: native windows linux-arm64

native:
	$(GO) build -trimpath -ldflags="$(BUILD_FLAGS)" -o bin/track-attack ./src

windows:
	GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags="$(BUILD_FLAGS) -H windowsgui" -o bin/track-attack-windows-amd64.exe ./src

linux-arm64:
	GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags="$(BUILD_FLAGS)" -o bin/track-attack-linux-arm64 ./src

run: native
	./bin/track-attack

check:
	$(GO) vet ./...

package: native
	tar -czf bin/track-attack-linux-amd64.tar.gz README.md LICENSE licenses docs/manual.md docs/images \
		docs/normandie_campaign/*.md docs/normandie_campaign/*.json docs/normandie_campaign/*.png -C bin track-attack
