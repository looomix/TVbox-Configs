package safehttp

import (
	"net"
	"testing"
)

func TestForbiddenIP(t *testing.T) {
	cases := []struct {
		ip            string
		allowLoopback bool
		forbidden     bool
	}{
		{"127.0.0.1", false, true},
		{"127.0.0.1", true, false},
		{"10.0.0.1", false, true},
		{"172.16.0.1", true, true},
		{"192.168.1.1", true, true},
		{"169.254.169.254", true, true},
		{"100.64.0.1", true, true},
		{"::1", false, true},
		{"fe80::1", true, true},
		{"8.8.8.8", false, false},
		{"2001:4860:4860::8888", false, false},
	}
	for _, c := range cases {
		ip := net.ParseIP(c.ip)
		if got := forbiddenIP(ip, c.allowLoopback); got != c.forbidden {
			t.Fatalf("forbiddenIP(%s, %v) = %v, want %v", c.ip, c.allowLoopback, got, c.forbidden)
		}
	}
}

func TestValidateURLRejectsPrivateTargets(t *testing.T) {
	bad := []string{
		"ftp://example.com/a",
		"http://127.0.0.1:8080/api",
		"http://10.0.0.1/api",
		"http://169.254.169.254/latest/meta-data/",
		"http://[::1]/api",
		"not-a-url",
	}
	for _, raw := range bad {
		if err := ValidateURL(raw, false); err == nil {
			t.Fatalf("ValidateURL(%q) should fail", raw)
		}
	}
	if err := ValidateURL("http://127.0.0.1:8080/api", true); err != nil {
		t.Fatalf("loopback should be allowed when explicitly requested: %v", err)
	}
}

func TestValidateURLAllowsPublicLiterals(t *testing.T) {
	if err := ValidateURL("http://8.8.8.8/api.php/provide/vod", false); err != nil {
		t.Fatalf("public literal rejected: %v", err)
	}
}
