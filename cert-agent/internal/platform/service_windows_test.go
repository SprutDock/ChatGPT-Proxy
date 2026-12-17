package platform

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestTaskXMLBytesAreUTF16LEWithBOM(t *testing.T) {
	definition := `<Task><Path>C:\Users\Тест\Proxy</Path></Task>`
	encoded := taskXMLBytes(definition)
	if !bytes.HasPrefix(encoded, []byte{0xff, 0xfe}) {
		t.Fatal("task XML is missing the UTF-16LE byte-order mark")
	}
	units := make([]uint16, (len(encoded)-2)/2)
	for index := range units {
		units[index] = uint16(encoded[2+index*2]) | uint16(encoded[3+index*2])<<8
	}
	if decoded := string(utf16.Decode(units)); decoded != definition || !strings.Contains(decoded, "Тест") {
		t.Fatalf("decoded task XML = %q", decoded)
	}
}

func TestStunnelStorePath(t *testing.T) {
	tests := []struct {
		name      string
		resources string
		path      string
		want      string
	}{
		{
			name:      "same drive stays relative",
			resources: `C:\Program Files\ChatGPT Proxy`,
			path:      `C:\Program Files\ChatGPT Proxy\server-ca.pem`,
			want:      "../server-ca.pem",
		},
		{
			name:      "state on another drive stays absolute",
			resources: `D:\Distrib\ChatGPT-Proxy\ChatGPT Proxy Files`,
			path:      `C:\Users\Test\AppData\Local\SprutDock\ChatGPT Proxy\identity\active\client.pem`,
			want:      "C:/Users/Test/AppData/Local/SprutDock/ChatGPT Proxy/identity/active/client.pem",
		},
		{
			name:      "app on another drive keeps resources relative",
			resources: `D:\Distrib\ChatGPT-Proxy\ChatGPT Proxy Files`,
			path:      `D:\Distrib\ChatGPT-Proxy\ChatGPT Proxy Files\server-ca.pem`,
			want:      "../server-ca.pem",
		},
		{
			name:      "absolute state on system drive",
			resources: `D:\Distrib\ChatGPT-Proxy\ChatGPT Proxy Files`,
			path:      `C:\Users\Test\AppData\Local\SprutDock\ChatGPT Proxy\stunnel.log`,
			want:      "C:/Users/Test/AppData/Local/SprutDock/ChatGPT Proxy/stunnel.log",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := StunnelStorePath(test.resources, test.path)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("StunnelStorePath() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestStunnelStorePathRejectsRelativeTarget(t *testing.T) {
	_, err := StunnelStorePath(`C:\Program Files\ChatGPT Proxy`, `relative\client.pem`)
	if !errors.Is(err, ErrStunnelPathUnavailable) {
		t.Fatalf("error = %v, want ErrStunnelPathUnavailable", err)
	}
}
