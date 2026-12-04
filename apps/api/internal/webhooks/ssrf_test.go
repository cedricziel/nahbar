package webhooks

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestForbiddenAddress(t *testing.T) {
	cases := []struct {
		ip        string
		forbidden bool
	}{
		{"127.0.0.1", true},
		{"::1", true},
		{"10.0.0.1", true},
		{"172.16.5.4", true},
		{"172.32.0.1", false},
		{"192.168.1.1", true},
		{"169.254.169.254", true},
		{"fe80::1", true},
		{"100.64.0.1", true},
		{"100.127.255.255", true},
		{"100.128.0.1", false},
		{"224.0.0.1", true},
		{"ff02::1", true},
		{"0.0.0.0", true},
		{"::", true},
		{"0.1.2.3", true},
		{"fc00::1", true},
		{"::ffff:127.0.0.1", true},
		{"::ffff:10.1.1.1", true},
		{"::127.0.0.1", true},
		{"::10.0.0.1", true},
		{"::1.2.3.4", true},
		{"64:ff9b::7f00:1", true},
		{"64:ff9b::808:808", true},
		{"64:ff9b:1::1", true},
		{"64:ff9b:1:ffff::1", true},
		{"2002:7f00:1::", true},
		{"2002:808:808::1", true},
		{"2001::1", true},
		{"2001:0:4136:e378:8000:63bf:3fff:fdd2", true},
		{"2001:1::1", false},
		{"fec0::1", true},
		{"feff::1", true},
		{"198.18.0.1", true},
		{"198.19.255.255", true},
		{"198.20.0.1", false},
		{"198.17.255.255", false},
		{"192.0.0.1", true},
		{"192.0.1.1", false},
		{"240.0.0.1", true},
		{"255.255.255.255", true},
		{"239.255.255.255", true},
		{"93.184.216.34", false},
		{"2606:4700:4700::1111", false},
	}
	for _, c := range cases {
		ip := net.ParseIP(c.ip)
		if ip == nil {
			t.Fatalf("bad test address %q", c.ip)
		}
		if got := ForbiddenAddress(ip); got != c.forbidden {
			t.Errorf("ForbiddenAddress(%s) = %v, want %v", c.ip, got, c.forbidden)
		}
	}
}

func TestValidateURL(t *testing.T) {
	cases := []struct {
		url          string
		allowPrivate bool
		ok           bool
	}{
		{"https://erp.example.org/hook", false, true},
		{"https://erp.example.org:8443/hook?x=1", false, true},
		{"http://erp.example.org/hook", false, false},
		{"ftp://erp.example.org/hook", false, false},
		{"https://127.0.0.1/hook", false, false},
		{"https://[::1]/hook", false, false},
		{"https://10.1.2.3/hook", false, false},
		{"https://100.64.0.9/hook", false, false},
		{"https://localhost/hook", false, false},
		{"https://LOCALHOST:8443/hook", false, false},
		{"https://localhost./hook", false, false},
		{"https://app.localhost/hook", false, false},
		{"https://db.internal/hook", false, false},
		{"https://a.b.internal./hook", false, false},
		{"https://internal/hook", false, false},
		{"https://notlocalhost.example.org/hook", false, true},
		{"https://internal.example.org/hook", false, true},
		{"https://localhost.example.org/hook", false, true},
		{"http://localhost:8080/hook", true, true},
		{"https://[::127.0.0.1]/hook", false, false},
		{"https://[64:ff9b::7f00:1]/hook", false, false},
		{"https://user:pw@erp.example.org/hook", false, false},
		{"https:///hook", false, false},
		{"erp.example.org/hook", false, false},
		{"", false, false},
		{"http://127.0.0.1:8080/hook", true, true},
		{"https://127.0.0.1/hook", true, true},
		{"gopher://127.0.0.1/", true, false},
	}
	for _, c := range cases {
		err := ValidateURL(c.url, c.allowPrivate)
		if (err == nil) != c.ok {
			t.Errorf("ValidateURL(%q, %v) = %v, want ok=%v", c.url, c.allowPrivate, err, c.ok)
		}
	}
}

func TestGuardedDialErrorWrapsTheSentinel(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	client := NewEngine(nil, Options{}).client
	_, err := client.Get("https://localhost:" + u.Port())
	if !errors.Is(err, ErrForbiddenAddress) {
		t.Fatalf("error %v does not wrap ErrForbiddenAddress", err)
	}
}
