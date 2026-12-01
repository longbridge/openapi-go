package signal

import (
	"context"
	"encoding/base64"
	"errors"
	nethttp "net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/longbridge/openapi-go/http"
)

// fakeJWT builds an unsigned JWT whose payload is the given JSON.
func fakeJWT(payload string) string {
	enc := base64.RawURLEncoding
	return enc.EncodeToString([]byte(`{"alg":"none"}`)) + "." + enc.EncodeToString([]byte(payload)) + ".sig"
}

// newCountingSignalContext returns a SignalContext using token against an
// httptest server, and a counter of the requests that server received.
func newCountingSignalContext(t *testing.T, token string) (*SignalContext, *int32) {
	t.Helper()
	var hits int32
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		var data string
		if r.URL.Path == "/v1/signals" {
			data = `{"signals":[{"id":"sign_1","symbol":"AAPL.US"}],"total":1}`
		} else {
			data = `{"signal":{"id":"sign_1","symbol":"AAPL.US"}}`
		}
		_, _ = w.Write([]byte(`{"code":0,"message":"","data":` + data + `}`))
	}))
	t.Cleanup(srv.Close)
	cli, err := http.New(
		http.WithURL(srv.URL),
		http.WithAppKey("key"),
		http.WithAppSecret("secret"),
		http.WithAccessToken(token),
	)
	if err != nil {
		t.Fatalf("http.New: %v", err)
	}
	return &SignalContext{httpClient: cli}, &hits
}

func TestSignalsRefusedForHongKongAccounts(t *testing.T) {
	tokens := map[string]string{
		"ac lb":                fakeJWT(`{"ac":"lb"}`),
		"ac lb_hk":             fakeJWT(`{"ac":"lb_hk"}`),
		"ac LB":                fakeJWT(`{"ac":"LB"}`),
		"ac padded LB_HK":      fakeJWT(`{"ac":" LB_HK "}`),
		"sub account_channel":  fakeJWT(`{"sub":"{\"account_channel\":\"lb_hk\"}"}`),
		"top account_channel":  fakeJWT(`{"account_channel":"lb"}`),
		"no channel":           fakeJWT(`{"sub":"{\"member_id\":1}"}`),
		"non-JWT token":        "plain_access_token",
		"undecodable JWT body": "a.!!!.c",
	}
	ctx := context.Background()
	for name, token := range tokens {
		sctx, hits := newCountingSignalContext(t, token)

		_, err := sctx.Signals(ctx, &SignalsOptions{SymbolName: "AAPL.US"})
		var hk *http.HongKongRestrictedError
		if !errors.As(err, &hk) {
			t.Errorf("%s: Signals err = %v, want *http.HongKongRestrictedError", name, err)
		} else if hk.Path != "/v1/signals" || hk.Feature != "signals" {
			t.Errorf("%s: Signals error = %+v", name, hk)
		}

		_, err = sctx.Signal(ctx, "sign_1")
		if !errors.As(err, &hk) {
			t.Errorf("%s: Signal err = %v, want *http.HongKongRestrictedError", name, err)
		} else if hk.Path != "/v1/signals/{signal_id}" {
			t.Errorf("%s: Signal error path = %q", name, hk.Path)
		}

		if n := atomic.LoadInt32(hits); n != 0 {
			t.Errorf("%s: %d requests sent, want 0", name, n)
		}
	}
}

func TestSignalsAllowedForOtherChannels(t *testing.T) {
	ctx := context.Background()
	for _, channel := range []string{"lb_sg", "lbus", "lb_papertrading"} {
		sctx, hits := newCountingSignalContext(t, fakeJWT(`{"ac":"`+channel+`"}`))

		resp, err := sctx.Signals(ctx, &SignalsOptions{SymbolName: "AAPL.US"})
		if err != nil {
			t.Fatalf("%s: Signals: %v", channel, err)
		}
		if resp.Total != 1 || len(resp.Signals) != 1 || resp.Signals[0].ID != "sign_1" {
			t.Errorf("%s: Signals = %+v", channel, resp)
		}

		s, err := sctx.Signal(ctx, "sign_1")
		if err != nil {
			t.Fatalf("%s: Signal: %v", channel, err)
		}
		if s.ID != "sign_1" {
			t.Errorf("%s: Signal ID = %q", channel, s.ID)
		}

		if n := atomic.LoadInt32(hits); n != 2 {
			t.Errorf("%s: %d requests sent, want 2", channel, n)
		}
	}
}

func TestSecurityFactsNotRestrictedForHongKong(t *testing.T) {
	sctx, hits := newCountingSignalContext(t, fakeJWT(`{"ac":"lb"}`))
	_, _ = sctx.SecurityFacts(context.Background(), &SecurityFactsOptions{})
	if n := atomic.LoadInt32(hits); n != 1 {
		t.Errorf("SecurityFacts sent %d requests, want 1", n)
	}
}
