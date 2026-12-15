GO ?= go
ARCH ?= $(shell $(GO) env GOARCH)
TOOLCHAIN := $(GO) -C toolchain
VERSION ?= $(shell date +%Y.%m.%d)
PKGREL ?= 1
PACKAGE_OUT ?= build/packages

.PHONY: all build quick linux darwin windows webapp package lint lint-app lint-source lint-e2e lint-toolchain test test-toolchain test-integration test-e2e test-e2e-ux-tty test-e2e-ux-web test-e2e-ux install clean

all: build

build:
	$(TOOLCHAIN) run ./build --arch=$(ARCH)

quick:
	$(TOOLCHAIN) run ./build --quick --arch=$(ARCH)

linux:
	$(TOOLCHAIN) run ./build --arch=$(ARCH) linux

darwin:
	$(TOOLCHAIN) run ./build --arch=$(ARCH) darwin

windows:
	$(TOOLCHAIN) run ./build --arch=$(ARCH) windows

webapp:
	$(TOOLCHAIN) run ./build-webapp

package:
	$(TOOLCHAIN) run ./package --arch=$(ARCH) --version=$(VERSION) --release=$(PKGREL) --out=$(PACKAGE_OUT)

lint: lint-source lint-app lint-e2e

lint-app:
	$(TOOLCHAIN) run ./lint -root ../app -tests

lint-source:
	$(TOOLCHAIN) run ./lint

lint-e2e:
	$(TOOLCHAIN) run ./lint -root ../e2e-tests -tests

lint-toolchain:
	$(TOOLCHAIN) run ./lint -root .

test:
	$(GO) -C source test ./...

test-toolchain:
	$(TOOLCHAIN) test ./...

test-integration:
	$(TOOLCHAIN) run ./test

test-e2e:
	$(GO) -C e2e-tests test ./... -count=1

test-e2e-ux-tty:
	$(GO) -C e2e-tests test ./ux/tty -count=1

test-e2e-ux-web:
	$(GO) -C e2e-tests test ./ux/web -count=1

test-e2e-ux: test-e2e-ux-tty test-e2e-ux-web

install:
	$(TOOLCHAIN) run ./install

clean:
	$(TOOLCHAIN) run ./clean
