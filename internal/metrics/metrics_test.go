package metrics

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSanitizeEndpoint(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		expected string
	}{
		{name: "empty", endpoint: "", expected: ""},
		{name: "bare host", endpoint: "backend.example.com", expected: "backend.example.com"},
		{name: "bare host with port", endpoint: "backend.example.com:4317", expected: "backend.example.com:4317"},
		{name: "url with scheme and port", endpoint: "https://backend.example.com:4318", expected: "https://backend.example.com:4318"},
		{name: "url with path", endpoint: "https://backend.example.com/otlp/v1/tenant-secret", expected: "https://backend.example.com"},
		{name: "url with query", endpoint: "https://backend.example.com:4318/v1?token=secret", expected: "https://backend.example.com:4318"},
		{name: "url with fragment", endpoint: "https://backend.example.com#secret", expected: "https://backend.example.com"},
		{name: "url with user info", endpoint: "https://user:password@backend.example.com:4318/path", expected: "https://backend.example.com:4318"}, //nolint:gosec // test input, not a credential
		{name: "bare host with user info", endpoint: "user:password@backend.example.com:4318", expected: "backend.example.com:4318"},
		{name: "bare host with path", endpoint: "backend.example.com:4318/path?token=secret", expected: "backend.example.com:4318"},
		{name: "ipv6", endpoint: "http://user:pw@[::1]:4318/path", expected: "http://[::1]:4318"},
		{name: "surrounding whitespace", endpoint: "  https://backend.example.com/path\n", expected: "https://backend.example.com"},
		{name: "invalid port", endpoint: "https://user:secret@backend.example.com:port/path", expected: ""},
		{name: "unparseable", endpoint: "http://%zz:secret", expected: ""},
		{name: "scheme without host", endpoint: "https://", expected: ""},
		{name: "scheme without host and path", endpoint: "https:///", expected: ""},
		{name: "passthrough triple-slash", endpoint: "passthrough:///backend.example.com:4317", expected: "passthrough://backend.example.com:4317"},
		{name: "dns triple-slash", endpoint: "dns:///backend.example.com:4317", expected: "dns://backend.example.com:4317"},
		{name: "xds triple-slash", endpoint: "xds:///backend.example.com:4317", expected: "xds://backend.example.com:4317"},
		{name: "triple-slash with user info and path", endpoint: "dns:///user:secret@backend.example.com:4317/path?token=x", expected: "dns://backend.example.com:4317"},
		{name: "triple-slash without authority", endpoint: "dns:///", expected: ""},
		{name: "scheme-relative", endpoint: "//backend.example.com/path", expected: "backend.example.com"},
		{name: "scheme-relative with port and user info", endpoint: "//user:secret@backend.example.com:4318/path", expected: "backend.example.com:4318"},
		{name: "invalid scheme", endpoint: "user:secret@backend.example.com/a://b", expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, sanitizeEndpoint(tt.endpoint))
		})
	}
}
