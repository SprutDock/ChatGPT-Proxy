package tunnel

import (
	"errors"
	"strings"
	"testing"
)

type timeoutError struct{}

func (timeoutError) Error() string   { return "read tcp 127.0.0.1:1->127.0.0.1:3128: i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

func TestDescribeProbeError(t *testing.T) {
	explained := describeProbeError(timeoutError{})
	if !strings.Contains(explained.Error(), "check DNS and network access to sprutdock.com") {
		t.Fatalf("timeout was not explained: %v", explained)
	}
	if !errors.Is(explained, timeoutError{}) {
		t.Fatalf("timeout cause was lost: %v", explained)
	}

	plain := errors.New("connection refused")
	if got := describeProbeError(plain); got != plain {
		t.Fatalf("non-timeout error was rewritten: %v", got)
	}
	if err := describeProbeError(nil); err != nil {
		t.Fatalf("nil error was not preserved: %v", err)
	}
}
