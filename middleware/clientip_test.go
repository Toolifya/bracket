package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func runClientIP(t *testing.T, config ClientIPConfig, remote string, headers map[string]string) (string, string, error) {
	t.Helper()
	middleware, err := ClientIP(config)
	if err != nil {
		return "", "", err
	}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = remote
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	context := http.NewContext(httptest.NewRecorder(), request)
	var from, key string
	err = middleware(func(c *http.Context) error {
		from = ClientIPFrom(c)
		key = ClientIPKey(c)
		return nil
	})(context)
	return from, key, err
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name    string
		config  ClientIPConfig
		remote  string
		headers map[string]string
		want    string
	}{
		{
			name:    "untrusted peer ignores header",
			remote:  "203.0.113.10:1234",
			headers: map[string]string{DefaultClientIPHeader: "198.51.100.5"},
			want:    "203.0.113.10",
		},
		{
			name:    "trusted proxy uses rightmost untrusted",
			config:  ClientIPConfig{TrustedProxies: []string{"10.0.0.0/8"}},
			remote:  "10.0.0.5:1234",
			headers: map[string]string{DefaultClientIPHeader: "203.0.113.9, 10.0.0.6"},
			want:    "203.0.113.9",
		},
		{
			name:    "all trusted uses leftmost",
			config:  ClientIPConfig{TrustedProxies: []string{"10.0.0.0/8"}},
			remote:  "10.0.0.5",
			headers: map[string]string{DefaultClientIPHeader: "10.0.0.10, 10.0.0.20"},
			want:    "10.0.0.10",
		},
		{
			name:    "single proxy address",
			config:  ClientIPConfig{TrustedProxies: []string{"192.0.2.1"}},
			remote:  "192.0.2.1:80",
			headers: map[string]string{DefaultClientIPHeader: "198.51.100.7"},
			want:    "198.51.100.7",
		},
		{
			name:    "ports and quotes",
			config:  ClientIPConfig{TrustedProxies: []string{"10.0.0.0/8"}},
			remote:  "10.0.0.5",
			headers: map[string]string{DefaultClientIPHeader: `"203.0.113.9:5555"`},
			want:    "203.0.113.9",
		},
		{
			name:    "invalid tokens are skipped",
			config:  ClientIPConfig{TrustedProxies: []string{"10.0.0.0/8"}},
			remote:  "10.0.0.5",
			headers: map[string]string{DefaultClientIPHeader: "unknown, 203.0.113.9"},
			want:    "203.0.113.9",
		},
		{
			name:    "ipv6",
			config:  ClientIPConfig{TrustedProxies: []string{"2001:db8::/32"}},
			remote:  "[2001:db8::5]:1234",
			headers: map[string]string{DefaultClientIPHeader: "2001:db9::9"},
			want:    "2001:db9::9",
		},
		{
			name:    "custom header",
			config:  ClientIPConfig{TrustedProxies: []string{"10.0.0.0/8"}, Header: "X-Real-IP"},
			remote:  "10.0.0.5",
			headers: map[string]string{"X-Real-IP": "198.51.100.8", DefaultClientIPHeader: "203.0.113.9"},
			want:    "198.51.100.8",
		},
		{
			name:    "header without trusted proxies",
			config:  ClientIPConfig{},
			remote:  "10.0.0.5",
			headers: map[string]string{DefaultClientIPHeader: "203.0.113.9"},
			want:    "10.0.0.5",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			from, key, err := runClientIP(t, test.config, test.remote, test.headers)
			if err != nil {
				t.Fatal(err)
			}
			if from != test.want {
				t.Fatalf("ClientIPFrom = %q, want %q", from, test.want)
			}
			if key != test.want {
				t.Fatalf("ClientIPKey = %q, want %q", key, test.want)
			}
		})
	}
}

func TestClientIPConfigErrors(t *testing.T) {
	if _, err := ClientIP(ClientIPConfig{Header: "bad header"}); err == nil {
		t.Fatal("invalid header accepted")
	}
	if _, err := ClientIP(ClientIPConfig{TrustedProxies: []string{""}}); err == nil {
		t.Fatal("empty trusted proxy accepted")
	}
	if _, err := ClientIP(ClientIPConfig{TrustedProxies: []string{"not-a-proxy"}}); err == nil {
		t.Fatal("invalid trusted proxy accepted")
	}
}

func TestClientIPNilContext(t *testing.T) {
	middleware, err := ClientIP(ClientIPConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if err := middleware(nil)(nil); err == nil || http.AsError(err).Status != http.StatusInternalServerError {
		t.Fatalf("error = %v", err)
	}
}

func TestClientIPFromWithoutMiddleware(t *testing.T) {
	tests := []struct {
		remote string
		want   string
	}{
		{"192.0.2.1:1234", "192.0.2.1"},
		{"[2001:db8::1]:443", "2001:db8::1"},
		{"192.0.2.1", "192.0.2.1"},
		{"", ""},
	}
	for _, test := range tests {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.RemoteAddr = test.remote
		got := ClientIPFrom(http.NewContext(httptest.NewRecorder(), request))
		if got != test.want {
			t.Errorf("remote %q = %q, want %q", test.remote, got, test.want)
		}
	}
	if got := ClientIPFrom(nil); got != "" {
		t.Errorf("nil context = %q", got)
	}
}
