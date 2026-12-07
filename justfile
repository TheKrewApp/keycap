set shell := ["bash", "-euo", "pipefail", "-c"]

repo := "TheKrewApp/keycap"
aur_packages := "keycap-bin keycap-git"
# Where the AUR repositories are cloned from and pushed to.
aur_remote := env_var_or_default("AUR_REMOTE", "ssh://aur@aur.archlinux.org")
release_version := `git describe --tags --abbrev=0 --match 'v*' 2>/dev/null | sed 's/^v//' || true`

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
    # --as-needed, as makepkg links: the gotk4 bindings name libgirepository,
    # which keycap never uses and gtk4 does not bring (keycap-bin depends on gtk4 alone).
    CGO_LDFLAGS="-Wl,--as-needed -Wl,-z,relro,-z,now" go build -buildmode=pie -trimpath -ldflags "-s -w {{ldflags}}" -o {{dist}}/keycap-linux-x64 .
    @! readelf -d {{dist}}/keycap-linux-x64 | grep -q girepository || { echo "keycap links libgirepository" >&2; exit 1; }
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

# Tag a release and push the tag: Jenkins builds, releases and publishes to the AUR.
tag version:
    @case "{{version}}" in v*) echo "give the version without the v: just tag 0.1.0" >&2; exit 1;; esac
    @[ "$(gh api repos/{{repo}} --jq .private 2>/dev/null)" != true ] || { echo "{{repo}} is private: the release and the AUR need it public" >&2; exit 1; }
    @test -z "$(git status --porcelain)" || { echo "working tree is dirty"; exit 1; }
    git tag -a "v{{version}}" -m "keycap v{{version}}"
    git push origin "v{{version}}"
    @echo "tag v{{version}} pushed"

# --------------------------------------------------------------------------
# AUR (keycap-bin from the release binary, keycap-git from the repo head).

# Point keycap-bin at a released version (default: the last tag), checksums and all.
aur version=release_version:
    #!/usr/bin/env bash
    set -euo pipefail
    [[ -n "{{version}}" ]] || { echo "no release tag found; pass a version"; exit 1; }
    release="https://github.com/{{repo}}/releases/download/v{{version}}"
    work=$(mktemp -d)
    trap 'rm -rf "$work"' EXIT
    curl --fail --silent --show-error --location -o "$work/keycap" "$release/keycap-linux-x64"
    curl --fail --silent --show-error --location -o "$work/source.tar.gz" \
        "https://github.com/{{repo}}/archive/refs/tags/v{{version}}.tar.gz"
    bin=$(sha256sum "$work/keycap" | cut -d' ' -f1)
    source=$(sha256sum "$work/source.tar.gz" | cut -d' ' -f1)
    file="packaging/aur/keycap-bin/PKGBUILD"
    sed -i "s|^pkgver=.*|pkgver={{version}}|; s|^pkgrel=.*|pkgrel=1|" "$file"
    # The whole list, in the order of source=(): it ends at the first ").
    sed -i "/^sha256sums=(/,/')\$/c\\sha256sums=('$bin'\\n            '$source')" "$file"
    echo "$file -> {{version}}"
    # keycap-git's pkgver() only runs at build time; the AUR listing reads the
    # static pkgver from .SRCINFO, so seed it with what pkgver() would print.
    git fetch --quiet --tags origin || true
    gitver=$(git describe --long --tags --abbrev=7 "v{{version}}" | sed 's/^v//; s/\([^-]*-g\)/r\1/; s/-/./g')
    file="packaging/aur/keycap-git/PKGBUILD"
    sed -i "s|^pkgver=.*|pkgver=$gitver|; s|^pkgrel=.*|pkgrel=1|" "$file"
    echo "$file -> $gitver"

# Push both AUR packages from this machine, after the release exists. Needs an AUR SSH key.
aur-publish version=release_version:
    #!/usr/bin/env bash
    set -euo pipefail
    just aur {{version}}
    work=$(mktemp -d)
    trap 'rm -rf "$work"' EXIT
    for package in {{aur_packages}}; do
        echo "==> $package"
        git clone --quiet "{{aur_remote}}/$package.git" "$work/$package"
        cp "packaging/aur/$package/PKGBUILD" "$work/$package/PKGBUILD"
        (
            cd "$work/$package"
            makepkg --printsrcinfo > .SRCINFO
            git add PKGBUILD .SRCINFO
            if git diff --cached --quiet; then
                echo "    already up to date"
            else
                git commit -qm "Update to {{version}}"
                if [[ -n "${DRY_RUN:-}" ]]; then
                    echo "    dry run, would push:"
                    git --no-pager show --stat --format='      %an: %s' HEAD
                else
                    git push --quiet origin HEAD:master   # the AUR takes master only
                    echo "    pushed"
                fi
            fi
        )
    done

# Build the AUR packages locally, to check them before they reach anyone.
aur-check *packages=aur_packages:
    #!/usr/bin/env bash
    set -euo pipefail
    for package in {{packages}}; do
        work=$(mktemp -d)
        cp "packaging/aur/$package/PKGBUILD" "$work/"
        (cd "$work" && makepkg --nodeps --clean)
        echo "built: $(ls "$work"/*.pkg.tar.zst)"
        rm -rf "$work"
    done
