package invite

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/netip"
	"strings"
	"unicode/utf8"
)

const (
	codePrefix      = "pawiu1."
	maxCodeLength   = 4096
	maxHostLength   = 253
	maxPasswordSize = 256
)

type endpoint struct {
	Host     string `json:"h"`
	Port     int    `json:"p"`
	Password string `json:"k,omitempty"`
}

// Encode makes a shareable code containing the server's address and password.
func Encode(host string, port int, password string) (string, error) {
	address := endpoint{Host: normalizeHost(host), Port: port, Password: password}
	if err := address.validate(); err != nil {
		return "", err
	}
	data, err := json.Marshal(address)
	if err != nil {
		return "", err
	}
	return codePrefix + base64.RawURLEncoding.EncodeToString(data), nil
}

// Decode reads the connection details from a shareable code.
func Decode(code string) (host string, port int, password string, err error) {
	code = strings.TrimSpace(code)
	if len(code) > maxCodeLength {
		return "", 0, "", errors.New("invite code is too long")
	}
	payload, ok := strings.CutPrefix(code, codePrefix)
	if !ok {
		return "", 0, "", errors.New("unrecognized invite code")
	}
	data, err := base64.RawURLEncoding.Strict().DecodeString(payload)
	if err != nil || strings.ContainsAny(payload, "\r\n") || !utf8.Valid(data) {
		return "", 0, "", errors.New("invalid invite code")
	}
	var address endpoint
	if err := json.Unmarshal(data, &address); err != nil {
		return "", 0, "", errors.New("invalid invite code")
	}
	address.Host = normalizeHost(address.Host)
	if err := address.validate(); err != nil {
		return "", 0, "", err
	}
	return address.Host, address.Port, address.Password, nil
}

func normalizeHost(host string) string {
	host = strings.TrimSpace(host)
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		ip, err := netip.ParseAddr(host[1 : len(host)-1])
		if err == nil && ip.Is6() {
			return ip.String()
		}
	}
	return host
}

func (address endpoint) validate() error {
	if !validHost(address.Host) {
		return errors.New("invalid server address in invite")
	}
	if address.Port < 1 || address.Port > 65535 {
		return errors.New("server port in invite must be between 1 and 65535")
	}
	if len(address.Password) > maxPasswordSize || !utf8.ValidString(address.Password) {
		return errors.New("invalid server password in invite")
	}
	return nil
}

func validHost(host string) bool {
	if host == "" || len(host) > maxHostLength {
		return false
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		if ip.Zone() != "" {
			return false
		}
		ip = ip.Unmap()
		return !ip.IsUnspecified() && !ip.IsMulticast()
	}
	for _, label := range strings.Split(strings.TrimSuffix(host, "."), ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, character := range label {
			switch {
			case character >= 'A' && character <= 'Z':
			case character >= 'a' && character <= 'z':
			case character >= '0' && character <= '9':
			case character == '-':
			default:
				return false
			}
		}
	}
	return true
}
