package http

import (
	"context"
	"errors"
	"testing"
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
	} {
		if got := IsHongKongAccountChannel(ch); got != want {
			t.Errorf("IsHongKongAccountChannel(%q) = %v, want %v", ch, got, want)
		}
	}
}

func TestHongKongRestrictedErrorMessage(t *testing.T) {
	c, err := New(WithAccessToken("not_a_jwt"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	err = c.CheckNotHongKongCtx(context.Background(), "signals", "/v1/signals")
	var hk *HongKongRestrictedError
	if !errors.As(err, &hk) {
		t.Fatalf("err = %v, want *HongKongRestrictedError", err)
	}
	const want = "signals are not available for Longbridge Hong Kong accounts (/v1/signals)"
	if err.Error() != want {
		t.Errorf("Error() = %q, want %q", err.Error(), want)
	}
	if hk.AccountChannel != "" {
		t.Errorf("AccountChannel = %q, want empty", hk.AccountChannel)
	}
}
