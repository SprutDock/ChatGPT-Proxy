package tunnel

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sprutdock/cert-agent/internal/platform"
	"sprutdock/cert-agent/internal/state"
)

const (
	proxyHost    = "sprutdock.com"
	ProxyURL     = "http://" + platform.ProxyAddress
	NoProxyHosts = "localhost,127.0.0.1,::1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,*.local"

	// VerifyTimeout must outlast the upstream DNS lookup stunnel repeats on every connection.
	VerifyTimeout = 45 * time.Second
	probeTimeout  = 25 * time.Second
)

func WriteStunnelConfig(p state.Paths) (bool, error) {
	return writeStunnelConfig(p, lookupProxyAddresses, time.Now)
}

func writeStunnelConfig(p state.Paths, lookup proxyLookup, now func() time.Time) (bool, error) {
	stunnelResources, stunnelState, err := platform.StunnelDirectories(p)
	if err != nil {
		return false, err
	}
	activeLink := filepath.Join(stunnelState, "identity", "active")
	certificatePath, err := platform.StunnelStorePath(stunnelResources, filepath.Join(activeLink, "client.pem"))
	if err != nil {
		return false, err
	}
	keyPath, err := platform.StunnelStorePath(stunnelResources, filepath.Join(activeLink, "client.key"))
	if err != nil {
		return false, err
	}
	caPath, err := platform.StunnelStorePath(stunnelResources, filepath.Join(stunnelResources, "server-ca.pem"))
	if err != nil {
		return false, err
	}
	proxyAddress := proxyEndpoint(p, lookup, now)
	stunnelLog := filepath.Join(stunnelState, "stunnel.log")
	for _, path := range []string{stunnelLog, certificatePath, keyPath, caPath} {
		if strings.ContainsAny(path, "\r\n") {
			return false, fmt.Errorf("%w: stunnel paths cannot contain line breaks", platform.ErrStunnelPathUnavailable)
		}
	}
	config := []string{
		"debug = 4",
		"output = " + platform.StunnelPath(stunnelLog),
		"[sprutdock-proxy]",
		"client = yes",
		"delay = yes",
		"sessionResume = no",
		"accept = " + platform.ProxyAddress,
		"connect = " + net.JoinHostPort(proxyAddress, "3128"),
		"cert = " + certificatePath,
		"key = " + keyPath,
		"CAfile = " + caPath,
		"verifyChain = yes",
		"sni = " + proxyHost,
		"checkHost = " + proxyHost,
		"sslVersionMin = TLSv1.2",
		"TIMEOUTconnect = 10",
	}
	if foreground := platform.StunnelForegroundOption(); foreground != "" {
		config = append([]string{foreground}, config...)
	}
	content := []byte(strings.Join(config, "\n") + "\n")
	current, err := os.ReadFile(p.StunnelConf)
	if err == nil && bytes.Equal(current, content) {
		return false, nil
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if err := state.WriteAtomic(p.StunnelConf, content, 0o600); err != nil {
		return false, err
	}
	return true, nil
}

func WaitForProxy(ctx context.Context, p state.Paths) error {
	var lastError error
	for {
		if err := platform.VerifyProxyOwner(p); err == nil {
			if err := probeProxy(ctx); err == nil {
				return nil
			} else {
				lastError = err
			}
		} else {
			if errors.Is(err, platform.ErrProxyOwnerConflict) {
				return err
			}
			lastError = err
		}
		select {
		case <-ctx.Done():
			if lastError != nil {
				return lastError
			}
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func probeProxy(ctx context.Context) error {
	dialer := net.Dialer{Timeout: 3 * time.Second}
	connection, err := dialer.DialContext(ctx, "tcp", platform.ProxyAddress)
	if err != nil {
		return err
	}
	defer connection.Close()
	deadline := time.Now().Add(probeTimeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	_ = connection.SetDeadline(deadline)
	if _, err := fmt.Fprintf(connection, "CONNECT example.com:443 HTTP/1.1\r\nHost: example.com:443\r\n\r\n"); err != nil {
		return err
	}
	response, err := http.ReadResponse(bufio.NewReader(connection), &http.Request{Method: "CONNECT"})
	if err != nil {
		return describeProbeError(err)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("proxy tunnel returned HTTP %d", response.StatusCode)
	}
	tlsConnection := tls.Client(connection, &tls.Config{MinVersion: tls.VersionTLS12, ServerName: "example.com"})
	return describeProbeError(tlsConnection.HandshakeContext(ctx))
}

func describeProbeError(err error) error {
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		return fmt.Errorf("the local proxy did not respond in time, check DNS and network access to %s: %w", proxyHost, err)
	}
	return err
}
