SHELL := /bin/sh
.DEFAULT_GOAL := dev
PORT ?= 8787
ARCH ?= arm64
GOFLAGS_BUILD := -trimpath -buildvcs=false -ldflags="-s -w"

.PHONY: deps dev check fmt generate test test-race browser build manager web cross stage clean

web/node_modules/.phase0: web/package.json web/package-lock.json
	npm --prefix web ci --no-fund --no-audit
	touch $@

deps: web/node_modules/.phase0
	cd backend && go mod download

manager:
	mkdir -p build
	cd backend && CGO_ENABLED=0 go build $(GOFLAGS_BUILD) -o ../build/manager ./cmd/manager

web: web/node_modules/.phase0
	npm --prefix web run build

build: manager web

dev: build
	./build/manager -port $(PORT)

generate: web/node_modules/.phase0
	npm --prefix web run generate

fmt: web/node_modules/.phase0
	cd backend && gofmt -w cmd internal
	npm --prefix web run format
	web/node_modules/.bin/prettier --write scripts/*.mjs

check: web/node_modules/.phase0
	cd backend && go mod verify && go mod tidy -diff && go vet ./...
	cd backend && files="$$(gofmt -l cmd internal)" && { test -z "$$files" || { echo "$$files"; exit 1; }; }
	node scripts/boundaries.mjs
	web/node_modules/.bin/prettier --check scripts/*.mjs
	npm --prefix web run check

test: manager web/node_modules/.phase0
	cd backend && go test ./...
	npm --prefix web test
	node --test tests/integration/api.mjs

test-race:
	cd backend && go test -race -count=1 ./...

browser: build
	node --test tests/integration/browser.mjs

cross:
	mkdir -p build
	cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=$(ARCH) go build $(GOFLAGS_BUILD) -o ../build/manager-linux-$(ARCH) ./cmd/manager

stage: cross web
	$(MAKE) -C packaging/openwrt stage ARCH=$(ARCH)

clean:
	rm -rf build web/dist
