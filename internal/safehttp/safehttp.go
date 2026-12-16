// Package safehttp provides HTTP clients that refuse to connect to private,
// loopback, link-local or cloud-metadata addresses. Source lists and probe
// targets come from untrusted upstreams and pull requests, so every outbound
// request in the generator goes through these guards (SSRF protection).
package safehttp

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxRedirects = 5

// forbiddenIP reports whether ip must not be reached. Loopback can be allowed
// explicitly for unit tests that use httptest servers.
func forbiddenIP(ip net.IP, allowLoopback bool) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() {
		return !allowLoopback
	}
	return ip.IsPrivate() ||
		cgnatRange(ip) ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified()
}

// cgnatRange matches carrier-grade NAT space 100.64.0.0/10, which is not
// covered by net.IP.IsPrivate.
func cgnatRange(ip net.IP) bool {
	v4 := ip.To4()
	return v4 != nil && v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127
}

func resolveAllowed(ctx context.Context, host string, allowLoopback bool) ([]net.IP, error) {
	h := strings.Trim(strings.TrimSpace(host), "[]")
	if h == "" {
		return nil, errors.New("empty host")
	}
	if ip := net.ParseIP(h); ip != nil {
		if forbiddenIP(ip, allowLoopback) {
			return nil, fmt.Errorf("blocked address %s", ip)
		}
		return []net.IP{ip}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, h)
	if err != nil {
		return nil, err
	}
	if len(addrs) == 0 {
		return nil, fmt.Errorf("no address for %s", h)
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, a := range addrs {
		// Require every resolved address to be public: otherwise a host with a
		// mixed DNS answer could be used to reach an internal service.
		if forbiddenIP(a.IP, allowLoopback) {
			return nil, fmt.Errorf("blocked address %s for %s", a.IP, h)
		}
		ips = append(ips, a.IP)
	}
	return ips, nil
}

// ValidateURL checks that raw is an http(s) URL whose host only resolves to
// public addresses.
func ValidateURL(raw string, allowLoopback bool) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	if u.Hostname() == "" {
		return errors.New("missing host")
	}
	if p := u.Port(); p != "" {
		for _, r := range p {
			if r < '0' || r > '9' {
				return fmt.Errorf("invalid port %q", p)
			}
		}
	}
	_, err = resolveAllowed(context.Background(), u.Hostname(), allowLoopback)
	return err
}

// NewTransport builds a transport whose dialer resolves the host and only
// connects to addresses that pass the SSRF guard.
func NewTransport(insecureSkipVerify, allowLoopback bool) *http.Transport {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	return &http.Transport{
		MaxIdleConns:          128,
		MaxIdleConnsPerHost:   4,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   8 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ForceAttemptHTTP2:     false,
		// #nosec G402 -- only third-party video endpoints are probed; no
		// credential or personal data is ever sent over this connection.
		TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify}, // #nosec G402 -- see comment above
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := resolveAllowed(ctx, host, allowLoopback)
			if err != nil {
				return nil, err
			}
			// Dial allowed addresses in parallel (Happy Eyeballs style). Many
			// dual-stack video hosts publish an IPv6 address that is unreachable
			// from the probe network; dialling sequentially would burn the whole
			// request timeout on IPv6 and never try IPv4.
			dialCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			type dialResult struct {
				conn net.Conn
				err  error
			}
			results := make(chan dialResult, len(ips))
			drain := func(remaining int) {
				go func() {
					for j := 0; j < remaining; j++ {
						if r := <-results; r.conn != nil {
							_ = r.conn.Close()
						}
					}
				}()
			}
			for _, ip := range ips {
				go func(ip net.IP) {
					conn, err := dialer.DialContext(dialCtx, network, net.JoinHostPort(ip.String(), port))
					results <- dialResult{conn: conn, err: err}
				}(ip)
			}
			var lastErr error
			for i := 0; i < len(ips); i++ {
				select {
				case <-ctx.Done():
					cancel()
					drain(len(ips) - i)
					return nil, ctx.Err()
				case res := <-results:
					if res.err == nil {
						cancel()
						drain(len(ips) - i - 1)
						return res.conn, nil
					}
					lastErr = res.err
				}
			}
			if lastErr == nil {
				lastErr = fmt.Errorf("no usable address for %s", host)
			}
			return nil, lastErr
		},
	}
}

// NewClient builds a guarded client with redirect validation and a hard cap on
// the number of redirects.
func NewClient(timeout time.Duration, insecureSkipVerify, allowLoopback bool) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: NewTransport(insecureSkipVerify, allowLoopback),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("stopped after %d redirects", maxRedirects)
			}
			return ValidateURL(req.URL.String(), allowLoopback)
		},
	}
}
