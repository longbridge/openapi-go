package http

import (
	"context"
	"errors"
	nhttp "net/http"
	"net/http/httptest"
	"net/url"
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

func TestIsHongKongAccount(t *testing.T) {
	for _, tc := range []struct {
		channel, appID string
		want           bool
	}{
		{"", "", true},
		{"lb", "", true},
		{" lb_hk ", "longbridge_sg", true},
		{"lb_papertrading", "longbridge", true},
		{"LB_PaperTrading", " Longbridge ", true},
		{" lb_papertrading ", "LONGBRIDGE", true},
		{"lb_papertrading", "longbridge_sg", false},
		{"lb_papertrading", "", false},
		{"lb_papertrading", "longbridge-x", false},
		{"lb_sg", "longbridge", false},
		{"lbus", "longbridge", false},
		{"lb_sg", "", false},
	} {
		if got := IsHongKongAccount(tc.channel, tc.appID); got != tc.want {
			t.Errorf("IsHongKongAccount(%q, %q) = %v, want %v", tc.channel, tc.appID, got, tc.want)
		}
	}
}

func TestAppIDFromToken(t *testing.T) {
	for name, tc := range map[string]struct {
		token, want string
	}{
		"sub":               {testjwt.Token(`{"sub":"{\"account_channel\":\"lb_papertrading\",\"app_id\":\"longbridge\"}"}`), "longbridge"},
		"sub trimmed":       {testjwt.Token(`{"sub":"{\"app_id\":\" Longbridge \"}"}`), "Longbridge"},
		"top-level":         {testjwt.Token(`{"ac":"lb_papertrading","app_id":"longbridge"}`), "longbridge"},
		"sub wins":          {testjwt.Token(`{"sub":"{\"app_id\":\"longbridge_sg\"}","app_id":"longbridge"}`), "longbridge_sg"},
		"empty sub skipped": {testjwt.Token(`{"sub":"{\"app_id\":\" \"}","app_id":"longbridge"}`), "longbridge"},
		"non-JSON sub":      {testjwt.Token(`{"sub":"12345","app_id":"longbridge"}`), "longbridge"},
		"non-string":        {testjwt.Token(`{"sub":"{\"app_id\":1}","app_id":2}`), ""},
		"api key token":     {testjwt.Token(`{"ac":"lb_papertrading","aaid":1}`), ""},
		"non-JWT":           {"plain_access_token", ""},
		"bearer prefix":     {"Bearer " + testjwt.Token(`{"app_id":"longbridge"}`), "longbridge"},
	} {
		if got := appIDFromToken(tc.token); got != tc.want {
			t.Errorf("%s: appIDFromToken = %q, want %q", name, got, tc.want)
		}
	}
}

func TestCheckSignalsAllowedHongKongPaperTrading(t *testing.T) {
	ctx := context.Background()
	tok := testjwt.Token(`{"sub":"{\"account_channel\":\"lb_papertrading\",\"app_id\":\"longbridge\"}"}`)
	for _, cc := range newCountingClients(t, tok) {
		err := cc.c.CheckSignalsAllowedCtx(ctx, "/v1/signals")
		var hk *HongKongRestrictedError
		if !errors.As(err, &hk) {
			t.Fatalf("%s: CheckSignalsAllowedCtx err = %v, want *HongKongRestrictedError", cc.name, err)
		}
		if hk.AccountChannel != "lb_papertrading" || hk.AppID != "longbridge" || hk.Path != "/v1/signals" {
			t.Errorf("%s: error = %+v", cc.name, hk)
		}
		if err := cc.c.Get(ctx, "/v1/signals/sign_1", nil, nil); !errors.As(err, &hk) {
			t.Errorf("%s: Get err = %v, want *HongKongRestrictedError", cc.name, err)
		}
		if n := atomic.LoadInt32(cc.hits); n != 0 {
			t.Errorf("%s: %d requests sent, want 0", cc.name, n)
		}
		ch, err := cc.c.AccountChannelCtx(ctx)
		if err != nil || ch != "lb_papertrading" {
			t.Errorf("%s: AccountChannelCtx = %q, %v", cc.name, ch, err)
		}
		id, err := cc.c.AppIDCtx(ctx)
		if err != nil || id != "longbridge" {
			t.Errorf("%s: AppIDCtx = %q, %v", cc.name, id, err)
		}
	}
	sg := testjwt.Token(`{"sub":"{\"account_channel\":\"lb_papertrading\",\"app_id\":\"longbridge_sg\"}"}`)
	for _, cc := range newCountingClients(t, sg) {
		if err := cc.c.CheckSignalsAllowedCtx(ctx, "/v1/signals"); err != nil {
			t.Errorf("%s: sg paper trading: CheckSignalsAllowedCtx = %v, want nil", cc.name, err)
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

// rewriteTransport sends every request to the httptest server at target,
// keeping its path, query and headers, so a client can use a production-like
// base URL without reaching the network.
type rewriteTransport struct {
	target *url.URL
}

func (t rewriteTransport) RoundTrip(r *nhttp.Request) (*nhttp.Response, error) {
	r2 := r.Clone(r.Context())
	r2.URL.Scheme = t.target.Scheme
	r2.URL.Host = t.target.Host
	r2.URL.User = nil
	r2.Host = t.target.Host
	return nhttp.DefaultTransport.RoundTrip(r2)
}

// countingClient is a Client against an httptest server with the number of
// requests that server received.
type countingClient struct {
	name string
	c    *Client
	hits *int32
}

// newCountingClients returns two Clients using token whose requests all land
// on one httptest server: one with the server's own URL as base URL, one with
// DefaultHttpUrl as base URL, its requests redirected to the server.
func newCountingClients(t *testing.T, token string) []countingClient {
	t.Helper()
	var out []countingClient
	for _, prod := range []bool{false, true} {
		hits := new(int32)
		srv := httptest.NewServer(nhttp.HandlerFunc(func(w nhttp.ResponseWriter, r *nhttp.Request) {
			atomic.AddInt32(hits, 1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":0,"message":"","data":{}}`))
		}))
		t.Cleanup(srv.Close)
		opts := []Option{WithAppKey("key"), WithAppSecret("secret"), WithAccessToken(token)}
		name := "httptest base"
		if prod {
			target, err := url.Parse(srv.URL)
			if err != nil {
				t.Fatalf("parse %s: %v", srv.URL, err)
			}
			opts = append(opts, WithURL(DefaultHttpUrl), WithClient(&nhttp.Client{Transport: rewriteTransport{target: target}}))
			name = "default base"
		} else {
			opts = append(opts, WithURL(srv.URL))
		}
		c, err := New(opts...)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		out = append(out, countingClient{name: name, c: c, hits: hits})
	}
	return out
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
	"/v1/signals/..;/x",
	"/v1/signals/%20../x",
}

// hostChangingPaths change the host, port or user info of the base URL once
// appended to it; they are refused for every account.
var hostChangingPaths = []string{
	":443/v1/signals",
	"@openapi.longbridge.com/v1/signals",
	":443/v1/quote",
	"@openapi.longbridge.com/v1/quote",
}

// noSlashPaths do not start with '/'; they are refused for every account.
var noSlashPaths = []string{"v1/signals", "v1/quote", ""}

func TestGenericRequestsRefuseSignalsForHongKong(t *testing.T) {
	ctx := context.Background()
	for name, token := range testjwt.Refused() {
		for _, cc := range newCountingClients(t, token) {
			name, c := name+", "+cc.name, cc.c
			for _, p := range append(testjwt.RefusedPaths(), "/v1/signals/..;/x", "/v1/signals/%20../x") {
				var out map[string]interface{}
				err := c.Get(ctx, p, nil, &out)
				var hk *HongKongRestrictedError
				if !errors.As(err, &hk) {
					t.Errorf("%s: Get %q err = %v, want *HongKongRestrictedError", name, p, err)
					continue
				}
				if hk.Path != p {
					t.Errorf("%s: error Path = %q, want %q", name, hk.Path, p)
				}
				if want := "signals are not available for this account. There is no alternative; do not retry."; err.Error() != want {
					t.Errorf("%s: Error() = %q, want %q", name, err.Error(), want)
				}
			}
			for _, p := range append(append([]string{}, hostChangingPaths...), noSlashPaths...) {
				var out map[string]interface{}
				if err := c.Get(ctx, p, nil, &out); err == nil {
					t.Errorf("%s: Get %q succeeded, want an error", name, p)
				}
			}
			if err := c.Post(ctx, "/v1/signals", map[string]string{}, nil); err == nil {
				t.Errorf("%s: Post /v1/signals succeeded", name)
			}
			if _, err := c.CallSSE(ctx, "GET", "/v1/signals/abc", nil); err == nil {
				t.Errorf("%s: CallSSE /v1/signals/abc succeeded", name)
			}
			if _, err := c.CallSSE(ctx, "GET", ":443/v1/signals/abc", nil); err == nil {
				t.Errorf("%s: CallSSE :443/v1/signals/abc succeeded", name)
			}
			if n := atomic.LoadInt32(cc.hits); n != 0 {
				t.Errorf("%s: %d requests sent, want 0", name, n)
			}

			for _, p := range testjwt.AllowedPaths() {
				var out map[string]interface{}
				if err := c.Get(ctx, p, nil, &out); err != nil {
					t.Errorf("%s: Get %s: %v", name, p, err)
				}
			}
			if n, want := atomic.LoadInt32(cc.hits), int32(len(testjwt.AllowedPaths())); n != want {
				t.Errorf("%s: allowed paths sent %d requests, want %d", name, n, want)
			}
		}
	}
}

func TestGenericRequestsAllowSignalsForOtherChannels(t *testing.T) {
	ctx := context.Background()
	for name, token := range testjwt.Allowed() {
		for _, cc := range newCountingClients(t, token) {
			name, c := name+", "+cc.name, cc.c
			for _, p := range cleanSignalPaths {
				var out map[string]interface{}
				if err := c.Get(ctx, p, nil, &out); err != nil {
					t.Errorf("%s: Get %s: %v", name, p, err)
				}
			}
			if n := atomic.LoadInt32(cc.hits); n != int32(len(cleanSignalPaths)) {
				t.Errorf("%s: %d requests sent, want %d", name, n, len(cleanSignalPaths))
			}
		}
	}
}

func TestInvalidRequestPathsRefusedForEveryAccount(t *testing.T) {
	ctx := context.Background()
	tokens := testjwt.Allowed()
	for name, token := range testjwt.Refused() {
		tokens[name] = token
	}
	for name, token := range tokens {
		for _, cc := range newCountingClients(t, token) {
			name, c := name+", "+cc.name, cc.c
			for _, p := range append(append([]string{}, hostChangingPaths...), noSlashPaths...) {
				var out map[string]interface{}
				err := c.Get(ctx, p, nil, &out)
				var ip *InvalidRequestPathError
				if !errors.As(err, &ip) {
					t.Errorf("%s: Get %q err = %v, want *InvalidRequestPathError", name, p, err)
				} else if ip.Path != p {
					t.Errorf("%s: error Path = %q, want %q", name, ip.Path, p)
				}
			}
			if n := atomic.LoadInt32(cc.hits); n != 0 {
				t.Errorf("%s: %d requests sent, want 0", name, n)
			}
		}
	}
}

// TestRequestURLCheckSeesTheBuiltURL shows the paths that bypassed the
// path-only check: isSignalsPath does not match them, yet the URL built from
// them is caught.
func TestRequestURLCheckSeesTheBuiltURL(t *testing.T) {
	for p, wantHost := range map[string]string{
		":443/v1/signals":                    "openapi.longbridge.com:443",
		"@openapi.longbridge.com/v1/signals": "openapi.longbridge.com",
	} {
		if isSignalsPath(p) {
			t.Errorf("isSignalsPath(%q) = true; the case no longer shows the bypass", p)
		}
		u, err := url.Parse(DefaultHttpUrl + p)
		if err != nil {
			t.Fatalf("parse %q: %v", p, err)
		}
		if u.Host != wantHost || u.Path != "/v1/signals" {
			t.Errorf("%q builds host %q path %q", p, u.Host, u.Path)
		}
		base, _ := url.Parse(DefaultHttpUrl)
		if sameOrigin(base, u) {
			t.Errorf("sameOrigin(%q) = true, want false", u)
		}
	}
	for _, p := range []string{"/v1/signals", "/v1/SIGNALS/x", "/v1/%73ignals", "/v1/signals/..;/x", "/v1/signals/%20../x", "/v1%2Fsignals"} {
		u, err := url.Parse(DefaultHttpUrl + p)
		if err != nil {
			t.Fatalf("parse %q: %v", p, err)
		}
		if !isSignalsURLPath(u.EscapedPath()) {
			t.Errorf("isSignalsURLPath(%q) = false, want true", u.EscapedPath())
		}
	}
	for _, p := range testjwt.AllowedPaths() {
		u, err := url.Parse(DefaultHttpUrl + p)
		if err != nil {
			t.Fatalf("parse %q: %v", p, err)
		}
		if isSignalsURLPath(u.EscapedPath()) {
			t.Errorf("isSignalsURLPath(%q) = true, want false", u.EscapedPath())
		}
	}
}

// TestCheckRequestURL checks the built URL on its own, without the check of
// the path as passed: the URLs built from ":443/v1/signals" and
// "@openapi.longbridge.com/v1/signals" are refused for every account.
func TestCheckRequestURL(t *testing.T) {
	ctx := context.Background()
	for _, tokens := range []map[string]string{testjwt.Refused(), testjwt.Allowed()} {
		for name, token := range tokens {
			c, err := New(WithURL(DefaultHttpUrl), WithAppKey("key"), WithAppSecret("secret"), WithAccessToken(token))
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			for _, p := range hostChangingPaths {
				u, err := url.Parse(DefaultHttpUrl + p)
				if err != nil {
					t.Fatalf("parse %q: %v", p, err)
				}
				var ip *InvalidRequestPathError
				if err := c.checkRequestURL(ctx, p, u); !errors.As(err, &ip) {
					t.Errorf("%s: checkRequestURL(%q) = %v, want *InvalidRequestPathError", name, p, err)
				}
			}
		}
	}
}

// TestBaseURLPathJoinsIntoSignals shows the check of the built URL catching a
// signal path the path as passed does not show: base URL ".../v1" plus
// "/signals".
func TestBaseURLPathJoinsIntoSignals(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		tokens  map[string]string
		refused bool
	}{{testjwt.Refused(), true}, {testjwt.Allowed(), false}} {
		for name, token := range tc.tokens {
			var hits int32
			srv := httptest.NewServer(nhttp.HandlerFunc(func(w nhttp.ResponseWriter, r *nhttp.Request) {
				atomic.AddInt32(&hits, 1)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"code":0,"message":"","data":{}}`))
			}))
			c, err := New(WithURL(srv.URL+"/v1"), WithAppKey("key"), WithAppSecret("secret"), WithAccessToken(token))
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			if isSignalsPath("/signals/abc") {
				t.Fatalf("isSignalsPath(/signals/abc) = true; the case no longer isolates the URL check")
			}
			var out map[string]interface{}
			err = c.Get(ctx, "/signals/abc", nil, &out)
			var hk *HongKongRestrictedError
			if tc.refused {
				if !errors.As(err, &hk) {
					t.Errorf("%s: err = %v, want *HongKongRestrictedError", name, err)
				}
				if n := atomic.LoadInt32(&hits); n != 0 {
					t.Errorf("%s: %d requests sent, want 0", name, n)
				}
			} else {
				if err != nil {
					t.Errorf("%s: %v", name, err)
				}
				if n := atomic.LoadInt32(&hits); n != 1 {
					t.Errorf("%s: %d requests sent, want 1", name, n)
				}
			}
			srv.Close()
		}
	}
}
