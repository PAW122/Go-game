package invite

import (
	"strings"
	"testing"
)

func TestInviteRoundTrip(t *testing.T) {
	tests := []struct {
		host     string
		wantHost string
		port     int
		password string
	}{
		{host: "192.168.10.12", wantHost: "192.168.10.12", port: 23456, password: "example"},
		{host: "[2001:db8::1]", wantHost: "2001:db8::1", port: 65535, password: "hash:ło!"},
		{host: "game.example.", wantHost: "game.example.", port: 1},
	}
	for _, test := range tests {
		t.Run(test.host, func(t *testing.T) {
			code, err := Encode(test.host, test.port, test.password)
			if err != nil {
				t.Fatal(err)
			}
			host, port, password, err := Decode(" " + code + "\r\n")
			if err != nil {
				t.Fatal(err)
			}
			if host != test.wantHost || port != test.port || password != test.password {
				t.Fatal("decoded connection details differ from the original")
			}
		})
	}
}

func TestInvalidInvite(t *testing.T) {
	for _, host := range []string{"https://example.com", "host:3000", "host/path", "example..com", "0.0.0.0", "ff02::1"} {
		if _, err := Encode(host, 3000, ""); err == nil {
			t.Errorf("accepted invalid server address %q", host)
		}
	}
	for _, port := range []int{0, 65536} {
		if _, err := Encode("localhost", port, ""); err == nil {
			t.Errorf("accepted invalid server port %d", port)
		}
	}
	for _, code := range []string{"other1.eyJ4IjoiYSJ9", codePrefix + "@", codePrefix + strings.Repeat("x", maxCodeLength)} {
		if _, _, _, err := Decode(code); err == nil {
			t.Error("accepted invalid invite code")
		}
	}
}
