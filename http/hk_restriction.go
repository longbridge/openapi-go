package http

import (
	"context"
	"net/url"
	"path"
	"strings"
)

// HongKongRestrictedError is returned, before any request is sent, when a
// Longbridge Hong Kong account (see IsHongKongAccountChannel) calls a signal
// API: GET /v1/signals or /v1/signals/{signal_id}, whether through
// signal.SignalContext or directly through Client.Get, Call or CallSSE.
type HongKongRestrictedError struct {
	// Path is the request path as passed by the caller, e.g.
	// "/v1/signals/sign_1".
	Path string
	// AccountChannel is the account channel read from the access token: "" when
	// the token is not a decodable JWT, "lb" when it names no channel.
	AccountChannel string
}

// Error returns e.g. "signals are not available for this account
// (/v1/signals/sign_1)".
func (e *HongKongRestrictedError) Error() string {
	return "signals are not available for this account (" + e.Path + ")"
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

// signalsPrefix is the path of the signal APIs refused to Hong Kong accounts.
const signalsPrefix = "/v1/signals"

// isSignalsPath reports whether a request path, once normalized, is
// /v1/signals or lies under it. Normalization drops the query and fragment,
// undoes percent-encoding (repeatedly, so double encoding does not slip
// through), collapses duplicate slashes, resolves "." and ".." and ignores a
// trailing slash; the comparison ignores case.
func isSignalsPath(p string) bool {
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	for i := 0; i < 3; i++ {
		u, err := url.PathUnescape(p)
		if err != nil || u == p {
			break
		}
		p = u
	}
	p = strings.ToLower(path.Clean("/" + p))
	return p == signalsPrefix || strings.HasPrefix(p, signalsPrefix+"/")
}

// checkSignalsAccess returns *HongKongRestrictedError when p is a signal API
// path and the current session is a Longbridge Hong Kong account, and nil
// otherwise. An error from obtaining an OAuth session's token is returned as
// is. The token is read only for signal paths.
func (c *Client) checkSignalsAccess(ctx context.Context, p string) error {
	if !isSignalsPath(p) {
		return nil
	}
	channel, err := c.AccountChannelCtx(ctx)
	if err != nil {
		return err
	}
	if IsHongKongAccountChannel(channel) {
		return &HongKongRestrictedError{Path: p, AccountChannel: channel}
	}
	return nil
}
