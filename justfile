set shell := ["bash", "-euo", "pipefail", "-c"]

build_version := `git describe --tags --always --dirty 2>/dev/null | sed 's/^v//' || echo dev`
ldflags := "-X main.version=" + build_version

# List the recipes.
default:
    @just --list --unsorted

# Build ./keycap (needs go, and gtk4 once the window is in).
build:
    go build -ldflags "{{ldflags}}" -o keycap .

# The unit tests: no display, no Hyprland (recorded answers from testdata/).
test:
    go test ./...

# gofmt and go vet (the gui tests' files too), as CI runs them.
lint:
    @out=$(gofmt -l .); if [ -n "$out" ]; then echo "gofmt needed:"; echo "$out"; exit 1; fi
    go vet ./...
    go vet -tags gui ./...

dist := "dist"

# The release binary, as CI publishes it: dist/keycap-linux-x64.
package:
    mkdir -p {{dist}}
    go build -buildmode=pie -trimpath -ldflags "-s -w {{ldflags}}" -o {{dist}}/keycap-linux-x64 .
    @ls -lh {{dist}}/keycap-linux-x64

# Remove build output.
clean:
    rm -rf {{dist}} keycap

# The window's tests: on a display of their own (gtk4-broadwayd), never yours.
gui-test:
    go test -count=1 -tags gui ./internal/ui/

# Build and put keycap in ~/.local/bin (what hypr-setup's SUPER+F1 runs).
install: build
    install -Dm755 keycap "$HOME/.local/bin/keycap"
