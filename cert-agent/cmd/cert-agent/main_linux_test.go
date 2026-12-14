package main

import (
	"reflect"
	"testing"

	"sprutdock/cert-agent/internal/tunnel"
)

func TestCheckInvocation(t *testing.T) {
	cases := []struct {
		name     string
		euid     int
		sudoUser string
		wantErr  bool
	}{
		{"regular user", 1000, "", false},
		{"root login session", 0, "", false},
		{"root through sudo", 0, "alice", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkInvocation(tc.euid, tc.sudoUser)
			if (err != nil) != tc.wantErr {
				t.Fatalf("checkInvocation(%d, %q) error = %v, wantErr %v", tc.euid, tc.sudoUser, err, tc.wantErr)
			}
		})
	}
}

func TestChatgptArguments(t *testing.T) {
	proxy := "--proxy-server=" + tunnel.ProxyURL
	cases := []struct {
		name string
		euid int
		args []string
		want []string
	}{
		{"regular user keeps arguments", 1000, []string{"--foo"}, []string{proxy, "--foo"}},
		{"root disables the sandbox", 0, []string{"--foo"}, []string{proxy, "--no-sandbox", "--foo"}},
		{"root without extra arguments", 0, nil, []string{proxy, "--no-sandbox"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := chatgptArguments(tc.euid, tc.args); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("chatgptArguments(%d, %v) = %v, want %v", tc.euid, tc.args, got, tc.want)
			}
		})
	}
}
