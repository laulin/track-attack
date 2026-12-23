GO := go
export PATH := $(CURDIR)/.local/go/bin:$(PATH)
BUILD_DATE := $(shell date -u +%Y-%m-%d)
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_FLAGS := -X main.buildDate=$(BUILD_DATE) -X main.buildCommit=$(COMMIT) -X main.buildTag=$${RELEASE_TAG}
PACKAGE_FILES := LICENSE manual.pdf
MANUAL_ENV := .local/manual-env
export CGO_ENABLED := 0
export GOPATH := $(CURDIR)/.local/gopath
export GOCACHE := $(CURDIR)/.local/cache

.PHONY: build init native windows linux-arm64 run check manual package packages
build: native windows linux-arm64

init:
	@if [ "$(GO)" = go ] && ! command -v go >/dev/null; then sh tools/install-go.sh; fi
	$(GO) mod download

native windows linux-arm64 check: | init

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

$(MANUAL_ENV)/.ready: tools/manual-requirements.txt
	python3 -m venv $(MANUAL_ENV)
	$(MANUAL_ENV)/bin/python -m pip install -r $<
	touch $@

manual: bin/manual.pdf

bin/manual.pdf: docs/manual.md $(wildcard docs/images/*.jpg) tools/manual.py tools/manual.css $(MANUAL_ENV)/.ready
	mkdir -p bin
	$(MANUAL_ENV)/bin/python tools/manual.py

bin/LICENSE: LICENSE $(wildcard licenses/*)
	mkdir -p bin
	cat LICENSE > $@
	for file in $(filter-out LICENSE,$^); do \
		printf '\n\n--- %s ---\n\n' "$$file" >> $@; cat "$$file" >> $@ || exit 1; \
	done

package: native manual bin/LICENSE
	tar -czf bin/track-attack-linux-amd64.tar.gz -C bin track-attack $(PACKAGE_FILES)

packages: package windows linux-arm64
	tar -czf bin/track-attack-linux-arm64.tar.gz -C bin track-attack-linux-arm64 $(PACKAGE_FILES)
	cd bin && zip -q -FS track-attack-windows-amd64.zip track-attack-windows-amd64.exe $(PACKAGE_FILES)
