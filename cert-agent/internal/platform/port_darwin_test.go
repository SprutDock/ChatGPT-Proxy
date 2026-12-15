//go:build darwin

package platform

import (
	"errors"
	"net"
	"testing"

	"sprutdock/cert-agent/internal/state"
)

func TestVerifyProxyOwnerDetectsForeignListener(t *testing.T) {
	paths := state.Paths{Resources: t.TempDir()}
	switch err := VerifyProxyOwner(paths); {
	case errors.Is(err, ErrProxyOwnerConflict):
		t.Skip("the proxy port is already occupied on this machine")
	case !errors.Is(err, errProxyNotListening):
		t.Fatalf("unexpected result for a free port: %v", err)
	}
	listener, err := net.Listen("tcp", ProxyAddress)
	if err != nil {
		t.Skipf("proxy port is unavailable: %v", err)
	}
	defer listener.Close()
	if err := VerifyProxyOwner(paths); !errors.Is(err, ErrProxyOwnerConflict) {
		t.Fatalf("expected owner conflict, got %v", err)
	}
}
