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
	for _, p := range append(testjwt.RefusedPaths(),
		"/v1//signals", "/v1/%2573ignals", "/v1/signals#frag", "/v1/foo/../signals",
		"v1/signals", "/v1/signals%3Fx", "/v1/%zz/../signals", "/v1/sig%0Anals") {
		if !isSignalsPath(p) {
			t.Errorf("isSignalsPath(%q) = false, want true", p)
		}
	}
	for _, p := range append(testjwt.AllowedPaths(), "/v1/facts/security_facts", "/v1/security_facts") {
		if isSignalsPath(p) {
			t.Errorf("isSignalsPath(%q) = true, want false", p)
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

// cleanSignalPaths are signal paths a request can be built for (no control
// characters), used to show other channels still reach the server.
var cleanSignalPaths = []string{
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
		for _, p := range testjwt.RefusedPaths() {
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
			if want := "signals are not available for this account; there is no alternative, do not retry (" + p + ")"; err.Error() != want {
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

		for _, p := range testjwt.AllowedPaths() {
			var out map[string]interface{}
			if err := c.Get(ctx, p, nil, &out); err != nil {
				t.Errorf("%s: Get %s: %v", name, p, err)
			}
		}
		if n, want := atomic.LoadInt32(hits), int32(len(testjwt.AllowedPaths())); n != want {
			t.Errorf("%s: allowed paths sent %d requests, want %d", name, n, want)
		}
	}
}

func TestGenericRequestsAllowSignalsForOtherChannels(t *testing.T) {
	ctx := context.Background()
	for name, token := range testjwt.Allowed() {
		c, hits := newCountingClient(t, token)
		for _, p := range cleanSignalPaths {
			var out map[string]interface{}
			if err := c.Get(ctx, p, nil, &out); err != nil {
				t.Errorf("%s: Get %s: %v", name, p, err)
			}
		}
		if n := atomic.LoadInt32(hits); n != int32(len(cleanSignalPaths)) {
			t.Errorf("%s: %d requests sent, want %d", name, n, len(cleanSignalPaths))
		}
	}
}
