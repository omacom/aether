.PHONY: build dev test clean

WAILS := $(shell command -v wails 2>/dev/null || echo $(HOME)/go/bin/wails)
WEBKIT_TAGS := $(shell pkg-config --exists webkit2gtk-4.0 2>/dev/null || echo "-tags webkit2_41")

build:
	$(WAILS) build $(WEBKIT_TAGS)

dev:
	$(WAILS) dev $(WEBKIT_TAGS)

test:
	go test -tags webkit2_41 ./...
	cd frontend && npm run check && npm test

clean:
	rm -rf build/bin
