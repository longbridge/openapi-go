package http

import (
	"context"
	"fmt"
	"strings"
)

// HongKongRestrictedError is returned, before any request is sent, by an API
// that is not offered to Longbridge Hong Kong accounts (see
// IsHongKongAccountChannel).
type HongKongRestrictedError struct {
	// Feature names what is restricted, e.g. "signals".
	Feature string
	// Path is the API path that was called, e.g. "/v1/signals".
	Path string
	// AccountChannel is the account channel read from the access token: "" when
	// the token is not a decodable JWT, "lb" when it names no channel.
	AccountChannel string
}

// Error returns e.g. "signals are not available for Longbridge Hong Kong
// accounts (/v1/signals)".
func (e *HongKongRestrictedError) Error() string {
	return fmt.Sprintf("%s are not available for Longbridge Hong Kong accounts (%s)", e.Feature, e.Path)
}

// IsHongKongAccountChannel reports whether an account channel, as returned by
// Client.AccountChannelCtx, belongs to a Longbridge Hong Kong account: "lb" or
// "lb_hk" (case-insensitive, surrounding spaces ignored). "" (the token is
// not a decodable JWT) counts as Hong Kong too; a decodable JWT that names no
// channel already reads as "lb". Every other channel ("lb_papertrading",
// "lb_sg", "lbus", ...) is not Hong Kong.
func IsHongKongAccountChannel(channel string) bool {
	ch := strings.TrimSpace(channel)
	return ch == "" || strings.EqualFold(ch, "lb") || strings.EqualFold(ch, "lb_hk")
}

// CheckNotHongKongCtx returns *HongKongRestrictedError when the current
// session is a Longbridge Hong Kong account (see IsHongKongAccountChannel),
// and nil otherwise. feature and path fill the error. An error from obtaining
// an OAuth session's token is returned as is.
func (c *Client) CheckNotHongKongCtx(ctx context.Context, feature, path string) error {
	channel, err := c.AccountChannelCtx(ctx)
	if err != nil {
		return err
	}
	if IsHongKongAccountChannel(channel) {
		return &HongKongRestrictedError{Feature: feature, Path: path, AccountChannel: channel}
	}
	return nil
}
