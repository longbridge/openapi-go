package http

import (
	"context"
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

// Error returns e.g. "signals are not available for this account; there is no
// alternative, do not retry (/v1/signals/sign_1)".
func (e *HongKongRestrictedError) Error() string {
	return "signals are not available for this account; there is no alternative, do not retry (" + e.Path + ")"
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

// maxPathDecodes bounds how many rounds of percent-decoding isSignalsPath
// applies.
const maxPathDecodes = 5

// isSignalsPath reports whether a request path is /v1/signals or lies under
// it, comparing case-insensitively. It matches if the path does so either as
// given or once normalized, so an encoded slash ("/v1/signals/x%2F..%2F..")
// cannot hide a signal path behind "..". Normalization treats '\' as '/',
// deletes tabs, newlines and carriage returns, undoes percent-encoding until
// it no longer changes (at most maxPathDecodes rounds; malformed escapes are
// kept as is), collapses duplicate slashes, resolves "." and ".." and ignores
// a trailing slash. At every stage the path is tried both whole and cut at the
// first ';', '?' or '#'. A false positive only refuses a request, so the
// matching errs on that side.
func isSignalsPath(p string) bool {
	s := p
	for i := 0; i <= maxPathDecodes; i++ {
		if matchesSignals(s) {
			return true
		}
		s = scrubPath(s)
		if matchesSignals(s) {
			return true
		}
		u := lenientUnescape(s)
		if u == s {
			break
		}
		s = u
	}
	return false
}

// matchesSignals reports whether s, whole or cut at the first ';', '?' or
// '#', and either as is or cleaned with path.Clean, is /v1/signals or lies
// under it.
func matchesSignals(s string) bool {
	candidates := []string{s}
	if i := strings.IndexAny(s, ";?#"); i >= 0 {
		candidates = append(candidates, s[:i])
	}
	for _, c := range candidates {
		for _, x := range []string{c, path.Clean("/" + c)} {
			x = strings.ToLower(x)
			if x == signalsPrefix || strings.HasPrefix(x, signalsPrefix+"/") {
				return true
			}
		}
	}
	return false
}

// scrubPath turns '\' into '/' and deletes tabs, newlines and carriage
// returns.
func scrubPath(s string) string {
	return strings.NewReplacer("\\", "/", "\t", "", "\n", "", "\r", "").Replace(s)
}

// lenientUnescape decodes every valid %XX escape in s and keeps malformed
// ones as they are, so one bad escape does not stop the rest from decoding.
func lenientUnescape(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			b.WriteByte(unhex(s[i+1])<<4 | unhex(s[i+2]))
			i += 2
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

func unhex(c byte) byte {
	switch {
	case '0' <= c && c <= '9':
		return c - '0'
	case 'a' <= c && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

// CheckSignalsAllowedCtx returns *HongKongRestrictedError (with path as its
// Path) when the current session is a Longbridge Hong Kong account (see
// IsHongKongAccountChannel), whatever the path, and nil otherwise. An error
// from obtaining an OAuth session's token is returned as is. signal.SignalContext
// calls it before every signal request; Call and CallSSE call it for every
// path that isSignalsPath matches.
func (c *Client) CheckSignalsAllowedCtx(ctx context.Context, path string) error {
	channel, err := c.AccountChannelCtx(ctx)
	if err != nil {
		return err
	}
	if IsHongKongAccountChannel(channel) {
		return &HongKongRestrictedError{Path: path, AccountChannel: channel}
	}
	return nil
}

// checkSignalsAccess applies CheckSignalsAllowedCtx to signal API paths only,
// so the token is read only for them.
func (c *Client) checkSignalsAccess(ctx context.Context, p string) error {
	if !isSignalsPath(p) {
		return nil
	}
	return c.CheckSignalsAllowedCtx(ctx, p)
}
