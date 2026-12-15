#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "$0")" && pwd)"
CERT_AGENT_DIR="${SPRU_CERT_AGENT_DIR:-$ROOT/cert-agent}"
CLIENT_CA_CHAIN_FILE="${SPRU_CLIENT_CA_CHAIN_FILE:-$ROOT/assets/client-ca-chain.pem}"
DIST="$ROOT/dist"
VERSION="$(awk -F'<|>' '/<key>CFBundleShortVersionString<\/key>/ { getline; print $3 }' \
    "$ROOT/Info.plist" 2>/dev/null || true)"

make_deb() {
    local architecture="$1" package="$2" version="${3:-$VERSION}"
    local deb_arch=amd64 prefix=/opt/chatgpt-proxy
    local root="$DIST/.deb-$architecture"

    if [[ "$architecture" == arm64 ]]; then
        deb_arch=arm64
    fi

    if ! command -v dpkg-deb >/dev/null; then
        echo 'dpkg-deb not found: install dpkg (brew install dpkg on macOS)' >&2
        return 1
    fi

    rm -rf -- "$root"
    install -d "$root/DEBIAN" "$root$prefix" "$root/usr/bin" "$root/usr/share/applications"
    cp -R "$package/." "$root$prefix/"
    ln -s "$prefix/chatgpt-proxy" "$root/usr/bin/chatgpt-proxy"
    cat >"$root$prefix/start.sh" <<'EOF'
#!/bin/sh
cd "$(dirname "$0")" || exit 1
if command -v chatgpt >/dev/null 2>&1; then
    ./chatgpt-proxy chatgpt
else
    ./chatgpt-proxy start
fi || { printf '\nFailed. Press Enter to close.\n'; read -r _; }
EOF
    cat >"$root/usr/share/applications/chatgpt-proxy.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=ChatGPT Proxy
Comment=Run the SprutDock proxy for ChatGPT and Codex CLI
Exec=$prefix/start.sh
Icon=utilities-terminal
Terminal=true
Categories=Network;
EOF
    cat >"$root/DEBIAN/control" <<EOF
Package: chatgpt-proxy
Version: $version
Architecture: $deb_arch
Maintainer: R3al1ty1 <dolfinikkonovalov@gmail.com>
Depends: stunnel4
Section: net
Priority: optional
Description: ChatGPT Proxy for Linux
 Runs the SprutDock certificate agent and a local stunnel proxy on
 127.0.0.1:3128 for ChatGPT Desktop and Codex CLI.
EOF
    chmod 755 "$root$prefix/start.sh"
    chmod 644 "$root/usr/share/applications/chatgpt-proxy.desktop"

    dpkg-deb --build --root-owner-group "$root" "$DIST/ChatGPT-Proxy-Linux-$architecture.deb"
    rm -rf -- "$root"
    echo "Created $DIST/ChatGPT-Proxy-Linux-$architecture.deb"
}

main() {
    : "${SPRU_SERVER_CA_FILE:?Set the public server CA file}"
    case "${SPRU_LINUX_ARCH:-all}" in
        all) ARCHITECTURES=(x64 arm64) ;;
        x64|arm64) ARCHITECTURES=("$SPRU_LINUX_ARCH") ;;
        *) echo 'SPRU_LINUX_ARCH must be x64, arm64, or all' >&2; return 1 ;;
    esac

    for certificate_file in "$CLIENT_CA_CHAIN_FILE" "$SPRU_SERVER_CA_FILE"; do
        if [[ ! -r "$certificate_file" ]] || grep -q -- 'PRIVATE KEY-----' "$certificate_file" ||
            ! openssl crl2pkcs7 -nocrl -certfile "$certificate_file" -out /dev/null; then
            echo "Expected a public PEM certificate bundle at $certificate_file" >&2
            return 1
        fi
    done
    if [[ $(awk '/-----BEGIN CERTIFICATE-----/ { count++ } END { print count+0 }' "$CLIENT_CA_CHAIN_FILE") -lt 2 ]] ||
       ! grep -q -- '-----BEGIN CERTIFICATE-----' "$SPRU_SERVER_CA_FILE"; then
        echo 'Provide the client issuing and root CAs and at least one server CA certificate' >&2
        return 1
    fi

    mkdir -p "$DIST"
    STAGE_DIR="$(mktemp -d "$DIST/.linux-build.XXXXXX")"
    trap 'rm -rf -- "$STAGE_DIR"' EXIT

    for architecture in "${ARCHITECTURES[@]}"; do
        goarch="$architecture"
        if [[ "$architecture" == x64 ]]; then
            goarch=amd64
        fi
        package="ChatGPT-Proxy-Linux-$architecture"
        mkdir "$STAGE_DIR/$package"
        install -m 644 "$CLIENT_CA_CHAIN_FILE" "$STAGE_DIR/$package/client-ca-chain.pem"
        install -m 644 "$SPRU_SERVER_CA_FILE" "$STAGE_DIR/$package/server-ca.pem"
        GOOS=linux GOARCH="$goarch" CGO_ENABLED=0 go -C "$CERT_AGENT_DIR" build \
            -trimpath -ldflags='-s -w' -o "$STAGE_DIR/$package/chatgpt-proxy" ./cmd/cert-agent
        COPYFILE_DISABLE=1 tar --format=ustar -czf "$STAGE_DIR/$package.tar.gz" -C "$STAGE_DIR" "$package"
        mv -f "$STAGE_DIR/$package.tar.gz" "$DIST/$package.tar.gz"
        echo "Created $DIST/$package.tar.gz"
        make_deb "$architecture" "$STAGE_DIR/$package"
    done
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
    main
fi
