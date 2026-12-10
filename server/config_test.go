package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadExplicitConfig(t *testing.T) {
	cases := []struct {
		name    string
		data    string
		want    serverConfig
		wantErr string
	}{
		{
			name: "valid",
			data: `{"Port":12345,"Password":"","MaxPlayers":2}`,
			want: serverConfig{Bind: "127.0.0.1", Port: 12345, MaxPlayers: 2},
		},
		{
			name: "missing player limit",
			data: `{"Port":12345}`,
			want: serverConfig{Bind: "127.0.0.1", Port: 12345, MaxPlayers: 10},
		},
		{
			name: "private LAN bind",
			data: `{"Bind":"192.168.1.80","Port":12345,"MaxPlayers":2}`,
			want: serverConfig{Bind: "192.168.1.80", Port: 12345, MaxPlayers: 2},
		},
		{
			name: "IPv6 loopback bind",
			data: `{"Bind":"::1","Port":12345,"MaxPlayers":2}`,
			want: serverConfig{Bind: "::1", Port: 12345, MaxPlayers: 2},
		},
		{
			name:    "wildcard bind",
			data:    `{"Bind":"0.0.0.0","Port":12345,"MaxPlayers":2}`,
			wantErr: "Bind must be",
		},
		{
			name:    "public bind",
			data:    `{"Bind":"203.0.113.8","Port":12345,"MaxPlayers":2}`,
			wantErr: "Bind must be",
		},
		{
			name:    "invalid port",
			data:    `{"Port":65536,"MaxPlayers":2}`,
			wantErr: "Port must be",
		},
		{
			name:    "invalid player limit",
			data:    `{"Port":12345,"MaxPlayers":0}`,
			wantErr: "MaxPlayers must be",
		},
		{
			name:    "malformed JSON",
			data:    `{`,
			wantErr: "parse server config",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "server.json")
			if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := loadConfig(path)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("loadConfig = %+v, %v, want %+v", got, err, tc.want)
			}
		})
	}
}
