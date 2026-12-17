package tunnel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sprutdock/cert-agent/internal/state"
)

func TestWriteStunnelConfigWithAppOnAnotherDrive(t *testing.T) {
	stateDirectory := t.TempDir()
	paths := state.NewPaths(`D:\Distrib\ChatGPT-Proxy\ChatGPT Proxy Files`, stateDirectory)

	changed, err := WriteStunnelConfig(paths)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected a new stunnel configuration")
	}
	data, err := os.ReadFile(paths.StunnelConf)
	if err != nil {
		t.Fatal(err)
	}
	config := string(data)
	active := filepath.ToSlash(filepath.Join(stateDirectory, "identity", "active"))
	for _, line := range []string{
		"output = " + filepath.ToSlash(filepath.Join(stateDirectory, "stunnel.log")),
		"cert = " + active + "/client.pem",
		"key = " + active + "/client.key",
		"CAfile = ../server-ca.pem",
	} {
		if !strings.Contains(config, line+"\n") {
			t.Fatalf("configuration is missing %q:\n%s", line, config)
		}
	}
	changed, err = WriteStunnelConfig(paths)
	if err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Fatal("unchanged cross-drive configuration was rewritten")
	}
}
