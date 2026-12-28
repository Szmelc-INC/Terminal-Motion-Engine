PREFIX ?= $(HOME)/.local
APPDIR  = $(PREFIX)/share/applications
ICONDIR = $(PREFIX)/share/icons/hicolor
# The file name matches the launcher Szmelc Core writes per user.
LAUNCHER = szmelc-termo.desktop
# DESKTOP=1 makes `make install` also put a shortcut on the desktop.
DESKTOP ?=

.PHONY: build install desktop-shortcut test bench clean

build:
	go build -trimpath -ldflags "-s -w" -o termo ./cmd/termo

install: build
	install -Dm755 termo $(PREFIX)/bin/termo
	install -Dm644 packaging/desktop/$(LAUNCHER) $(APPDIR)/$(LAUNCHER)
	install -Dm644 packaging/desktop/termo.svg $(ICONDIR)/scalable/apps/termo.svg
	for s in 256 128 64 32; do install -Dm644 packaging/desktop/termo-$$s.png $(ICONDIR)/$${s}x$$s/apps/termo.png || exit 1; done
	@if [ "$(DESKTOP)" = 1 ]; then $(MAKE) --no-print-directory desktop-shortcut; fi

desktop-shortcut:
	@dir=$$(xdg-user-dir DESKTOP 2>/dev/null); dir=$${dir:-$$HOME/Desktop}; \
	install -Dm755 packaging/desktop/$(LAUNCHER) "$$dir/$(LAUNCHER)" && echo "shortcut: $$dir/$(LAUNCHER)"

test:
	go vet ./...
	go test ./...

bench:
	go test ./internal/engine -run XXX -bench . -benchtime 300x

clean:
	rm -f termo
