package signal

import (
	"context"
	"errors"
	nethttp "net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/longbridge/openapi-go/http"
	"github.com/longbridge/openapi-go/internal/testjwt"
)

// newCountingSignalContext returns a SignalContext using token against an
// httptest server, and a counter of the requests that server received.
func newCountingSignalContext(t *testing.T, token string) (*SignalContext, *int32) {
	t.Helper()
	var hits int32
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		var data string
		switch r.URL.Path {
		case "/v1/signals":
			data = `{"signals":[{"id":"sign_1","symbol":"AAPL.US"}],"total":1}`
		case "/v1/signals/sign_1":
			data = `{"signal":{"id":"sign_1","symbol":"AAPL.US"}}`
		default:
			data = `{"facts":[]}`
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
	ctx := context.Background()
	for name, token := range testjwt.Refused() {
		sctx, hits := newCountingSignalContext(t, token)

		_, err := sctx.Signals(ctx, &SignalsOptions{SymbolName: "AAPL.US"})
		var hk *http.HongKongRestrictedError
		if !errors.As(err, &hk) {
			t.Errorf("%s: Signals err = %v, want *http.HongKongRestrictedError", name, err)
		} else if hk.Path != "/v1/signals" {
			t.Errorf("%s: Signals error path = %q", name, hk.Path)
		}

		_, err = sctx.Signal(ctx, "sign_1")
		if !errors.As(err, &hk) {
			t.Errorf("%s: Signal err = %v, want *http.HongKongRestrictedError", name, err)
		} else if hk.Path != "/v1/signals/sign_1" {
			t.Errorf("%s: Signal error path = %q, want the real signal ID", name, hk.Path)
		}

		for _, id := range []string{"x/../..", "x%2F..%2F.."} {
			if _, err := sctx.Signal(ctx, id); !errors.As(err, &hk) {
				t.Errorf("%s: Signal(%q) err = %v, want *http.HongKongRestrictedError", name, id, err)
			}
		}

		if n := atomic.LoadInt32(hits); n != 0 {
			t.Errorf("%s: %d requests sent, want 0", name, n)
		}

		if _, err := sctx.SecurityFacts(ctx, &SecurityFactsOptions{}); err != nil {
			t.Errorf("%s: SecurityFacts: %v", name, err)
		}
		if n := atomic.LoadInt32(hits); n != 1 {
			t.Errorf("%s: SecurityFacts sent %d requests, want 1", name, n)
		}
	}
}

func TestSignalsAllowedForOtherChannels(t *testing.T) {
	ctx := context.Background()
	for name, token := range testjwt.Allowed() {
		sctx, hits := newCountingSignalContext(t, token)

		resp, err := sctx.Signals(ctx, &SignalsOptions{SymbolName: "AAPL.US"})
		if err != nil {
			t.Fatalf("%s: Signals: %v", name, err)
		}
		if resp.Total != 1 || len(resp.Signals) != 1 || resp.Signals[0].ID != "sign_1" {
			t.Errorf("%s: Signals = %+v", name, resp)
		}

		s, err := sctx.Signal(ctx, "sign_1")
		if err != nil {
			t.Fatalf("%s: Signal: %v", name, err)
		}
		if s.ID != "sign_1" {
			t.Errorf("%s: Signal ID = %q", name, s.ID)
		}

		if n := atomic.LoadInt32(hits); n != 2 {
			t.Errorf("%s: %d requests sent, want 2", name, n)
		}
	}
}
