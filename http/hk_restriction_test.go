package http

import (
	"context"
	"errors"
	nhttp "net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/longbridge/openapi-go/internal/testjwt"
)

func TestIsHongKongAccountChannel(t *testing.T) {
	for ch, want := range map[string]bool{
		"":                true,
		"lb":              true,
		"LB":              true,
		" lb_hk ":         true,
		"Lb_Hk":           true,
		"lb_papertrading": false,
		"lb_sg":           false,
		"lbsg":            false,
		"lbus":            false,
		"lb_us":           false,
		"us_lb_apex":      false,
	} {
		if got := IsHongKongAccountChannel(ch); got != want {
			t.Errorf("IsHongKongAccountChannel(%q) = %v, want %v", ch, got, want)
		}
	}
}

func TestAccountChannelLenientBase64(t *testing.T) {
	tok := testjwt.StdPaddedToken(`{"ac":"lb_sg",` + testjwt.StdPaddedFiller + `}`)
	payload := strings.Split(tok, ".")[1]
	if !strings.ContainsAny(payload, "+/") || !strings.HasSuffix(payload, "=") {
		t.Fatalf("payload %q does not exercise the standard alphabet with padding", payload)
	}
	if got := accountChannelFromToken(tok); got != "lb_sg" {
		t.Errorf("std padded payload: channel = %q, want lb_sg", got)
	}
	if got := accountChannelFromToken(testjwt.Token(`{"ac":"lb_sg"}`)); got != "lb_sg" {
		t.Errorf("raw url payload: channel = %q, want lb_sg", got)
	}
}

func TestIsSignalsPath(t *testing.T) {
	for p, want := range map[string]bool{
		"/v1/signals":              true,
		"/v1/signals/":             true,
		"/v1/signals/abc":          true,
		"/v1/./signals":            true,
		"//v1/signals":             true,
		"/v1//signals":             true,
		"/v1/%73ignals":            true,
		"/v1/%2573ignals":          true,
		"/v1/signals?x=1":          true,
		"/v1/signals#frag":         true,
		"/v1/foo/../signals":       true,
		"/V1/Signals":              true,
		"v1/signals":               true,
		"/v1/security_facts":       false,
		"/v1/facts/security_facts": false,
		"/v1/signalsx":             false,
		"/v2/signals":              false,
		"/v1/quote/signals":        false,
	} {
		if got := isSignalsPath(p); got != want {
			t.Errorf("isSignalsPath(%q) = %v, want %v", p, got, want)
		}
	}
}

// newCountingClient returns a Client using token against an httptest server
// and a counter of the requests that server received.
func newCountingClient(t *testing.T, token string) (*Client, *int32) {
	t.Helper()
	var hits int32
	srv := httptest.NewServer(nhttp.HandlerFunc(func(w nhttp.ResponseWriter, r *nhttp.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"","data":{}}`))
	}))
	t.Cleanup(srv.Close)
	c, err := New(WithURL(srv.URL), WithAppKey("key"), WithAppSecret("secret"), WithAccessToken(token))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c, &hits
}

var signalPaths = []string{
	"/v1/signals",
	"/v1/./signals",
	"//v1/signals",
	"/v1/signals/",
	"/v1/%73ignals",
	"/v1/signals?x=1",
	"/v1/signals/abc",
}

func TestGenericRequestsRefuseSignalsForHongKong(t *testing.T) {
	ctx := context.Background()
	for name, token := range testjwt.Refused() {
		c, hits := newCountingClient(t, token)
		for _, p := range signalPaths {
			var out map[string]interface{}
			err := c.Get(ctx, p, nil, &out)
			var hk *HongKongRestrictedError
			if !errors.As(err, &hk) {
				t.Errorf("%s: Get %s err = %v, want *HongKongRestrictedError", name, p, err)
				continue
			}
			if hk.Path != p {
				t.Errorf("%s: error Path = %q, want %q", name, hk.Path, p)
			}
			if want := "signals are not available for this account (" + p + ")"; err.Error() != want {
				t.Errorf("%s: Error() = %q, want %q", name, err.Error(), want)
			}
		}
		if err := c.Post(ctx, "/v1/signals", map[string]string{}, nil); err == nil {
			t.Errorf("%s: Post /v1/signals succeeded", name)
		}
		if _, err := c.CallSSE(ctx, "GET", "/v1/signals/abc", nil); err == nil {
			t.Errorf("%s: CallSSE /v1/signals/abc succeeded", name)
		}
		if n := atomic.LoadInt32(hits); n != 0 {
			t.Errorf("%s: %d requests sent, want 0", name, n)
		}

		var out map[string]interface{}
		if err := c.Get(ctx, "/v1/security_facts", nil, &out); err != nil {
			t.Errorf("%s: Get /v1/security_facts: %v", name, err)
		}
		if n := atomic.LoadInt32(hits); n != 1 {
			t.Errorf("%s: /v1/security_facts sent %d requests, want 1", name, n)
		}
	}
}

func TestGenericRequestsAllowSignalsForOtherChannels(t *testing.T) {
	ctx := context.Background()
	for name, token := range testjwt.Allowed() {
		c, hits := newCountingClient(t, token)
		for _, p := range signalPaths {
			var out map[string]interface{}
			if err := c.Get(ctx, p, nil, &out); err != nil {
				t.Errorf("%s: Get %s: %v", name, p, err)
			}
		}
		if n := atomic.LoadInt32(hits); n != int32(len(signalPaths)) {
			t.Errorf("%s: %d requests sent, want %d", name, n, len(signalPaths))
		}
	}
}
