#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "$0")" && pwd)"
CERT_AGENT_DIR="${SPRU_CERT_AGENT_DIR:-$ROOT/cert-agent}"
CLIENT_CA_CHAIN_FILE="${SPRU_CLIENT_CA_CHAIN_FILE:-$ROOT/assets/client-ca-chain.pem}"
DIST="$ROOT/dist"

: "${SPRU_SERVER_CA_FILE:?Set the public server CA file}"
case "${SPRU_LINUX_ARCH:-all}" in
    all) ARCHITECTURES=(x64 arm64) ;;
    x64|arm64) ARCHITECTURES=("$SPRU_LINUX_ARCH") ;;
    *) echo 'SPRU_LINUX_ARCH must be x64, arm64, or all' >&2; exit 1 ;;
esac

for certificate_file in "$CLIENT_CA_CHAIN_FILE" "$SPRU_SERVER_CA_FILE"; do
    if [[ ! -r "$certificate_file" ]] || grep -q -- 'PRIVATE KEY-----' "$certificate_file" ||
        ! openssl crl2pkcs7 -nocrl -certfile "$certificate_file" -out /dev/null; then
        echo "Expected a public PEM certificate bundle at $certificate_file" >&2
        exit 1
    fi
done
if [[ $(awk '/-----BEGIN CERTIFICATE-----/ { count++ } END { print count+0 }' "$CLIENT_CA_CHAIN_FILE") -lt 2 ]] ||
   ! grep -q -- '-----BEGIN CERTIFICATE-----' "$SPRU_SERVER_CA_FILE"; then
    echo 'Provide the client issuing and root CAs and at least one server CA certificate' >&2
    exit 1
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
done
