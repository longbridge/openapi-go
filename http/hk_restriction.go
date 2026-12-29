package http

import (
	"context"
	"net/url"
	"path"
	"strings"
)

// signalsRefusedMessage is the message of every HongKongRestrictedError.
const signalsRefusedMessage = "signals are not available for this account. There is no alternative; do not retry."

// HongKongRestrictedError is returned, before any request is sent, when a
// Longbridge Hong Kong account (see IsHongKongAccount) calls a signal
// API: GET /v1/signals or /v1/signals/{signal_id}, whether through
// signal.SignalContext or directly through Client.Get, Call or CallSSE.
type HongKongRestrictedError struct {
	// Path is the request path as passed by the caller, e.g.
	// "/v1/signals/sign_1". It is kept out of Error, as it may hold control
	// characters.
	Path string
	// AccountChannel is the account channel read from the access token: "" when
	// the token is not a decodable JWT, "lb" when it names no channel.
	AccountChannel string
	// AppID is the app id read from the access token (see Client.AppIDCtx):
	// "" when the token names none or is not a decodable JWT.
	AppID string
}

// Error returns "signals are not available for this account. There is no
// alternative; do not retry.", whatever the path.
func (e *HongKongRestrictedError) Error() string {
	return signalsRefusedMessage
}

// InvalidRequestPathError is returned, for every account and before any
// request is sent, when the path passed to Client.Get, Post, Put, Delete,
// Call or CallSSE does not start with '/', or when appending it to the
// configured base URL would change that URL's scheme, user info, host or port
// (e.g. ":443/v1/x" or "@other.host/v1/x") or leave its path.
type InvalidRequestPathError struct {
	// Path is the request path as passed by the caller. It is kept out of
	// Error, as it may hold control characters.
	Path string
}

// Error returns a fixed message that does not include the path.
func (e *InvalidRequestPathError) Error() string {
	return "invalid request path: it must start with '/' and must not change the scheme, user info, host or port of the base URL"
}

// IsHongKongAccountChannel reports whether an account channel, as returned by
// Client.AccountChannelCtx, is a Longbridge Hong Kong channel: "lb" or
// "lb_hk" (case-insensitive, surrounding spaces ignored). "" (the token is
// not a decodable JWT) counts as Hong Kong too; a decodable JWT that names no
// channel already reads as "lb". Every other channel ("lb_papertrading",
// "lb_sg", "lbus", ...) is not a Hong Kong channel.
//
// The channel alone does not identify every Hong Kong account: a Hong Kong
// member's paper-trading account has channel "lb_papertrading". Use
// IsHongKongAccount, which also takes the token's app id, to decide whether
// an account is a Hong Kong account.
//
// Deprecated: Use IsHongKongAccount, which also covers Hong Kong paper-trading
// accounts.
func IsHongKongAccountChannel(channel string) bool {
	ch := strings.TrimSpace(channel)
	return ch == "" || strings.EqualFold(ch, "lb") || strings.EqualFold(ch, "lb_hk")
}

// hongKongAppID is the app id of tokens issued to the Longbridge Hong Kong
// app.
const hongKongAppID = "longbridge"

// IsHongKongAccount reports whether an account, given its account channel (as
// returned by Client.AccountChannelCtx) and its token's app id (as returned
// by Client.AppIDCtx), is a Longbridge Hong Kong account. It is when
// IsHongKongAccountChannel(channel) holds, or when the channel contains
// "papertrading" and the app id is "longbridge" (both case-insensitive,
// surrounding spaces ignored): a Hong Kong member's paper-trading account.
// Paper-trading accounts of other apps (e.g. app id "longbridge_sg"), and
// paper-trading tokens that name no app id (API-key tokens), are not Hong
// Kong accounts, nor are real accounts of other channels on the "longbridge"
// app (e.g. "lb_sg").
func IsHongKongAccount(channel, appID string) bool {
	if IsHongKongAccountChannel(channel) {
		return true
	}
	ch := strings.ToLower(strings.TrimSpace(channel))
	return strings.Contains(ch, "papertrading") && strings.EqualFold(strings.TrimSpace(appID), hongKongAppID)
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
// IsHongKongAccount, applied to the account channel and app id read from the
// access token as by AccountChannelCtx and AppIDCtx), whatever the path, and
// nil otherwise. An error from obtaining an OAuth session's token is returned
// as is. signal.SignalContext calls it before every signal request; Call and
// CallSSE call it for every path that isSignalsPath matches, and for every
// request whose built URL is a signal path (see checkRequestURL).
func (c *Client) CheckSignalsAllowedCtx(ctx context.Context, path string) error {
	token, err := c.accessTokenCtx(ctx)
	if err != nil {
		return err
	}
	channel := accountChannelFromToken(token)
	appID := appIDFromToken(token)
	if IsHongKongAccount(channel, appID) {
		return &HongKongRestrictedError{Path: path, AccountChannel: channel, AppID: appID}
	}
	return nil
}

// checkSignalsAccess checks the path passed to Call or CallSSE before the
// request is built: it returns *InvalidRequestPathError when the path does not
// start with '/', and applies CheckSignalsAllowedCtx when isSignalsPath
// matches it, so the token is read only for signal paths. The request built
// from the path is checked again by checkRequestURL.
func (c *Client) checkSignalsAccess(ctx context.Context, p string) error {
	if !strings.HasPrefix(p, "/") {
		return &InvalidRequestPathError{Path: p}
	}
	if !isSignalsPath(p) {
		return nil
	}
	return c.CheckSignalsAllowedCtx(ctx, p)
}

// checkRequestURL checks the URL actually requested, u, built by appending
// the caller's path p to the base URL. It returns *InvalidRequestPathError
// when u's scheme, user info, host or port differs from the base URL's, or
// when u's path does not start with the base URL's path. It then applies
// CheckSignalsAllowedCtx (with p as the error's Path) when u's path, taken
// both whole and relative to the base URL's path, is a signal path: either by
// isSignalsURLPath or by isSignalsPath.
func (c *Client) checkRequestURL(ctx context.Context, p string, u *url.URL) error {
	base, err := url.Parse(c.opts.URL)
	if err != nil {
		return err
	}
	if !sameOrigin(base, u) {
		return &InvalidRequestPathError{Path: p}
	}
	escaped := u.EscapedPath()
	basePath := strings.TrimSuffix(base.EscapedPath(), "/")
	if !strings.HasPrefix(escaped, basePath) {
		return &InvalidRequestPathError{Path: p}
	}
	for _, x := range []string{escaped, strings.TrimPrefix(escaped, basePath)} {
		if isSignalsURLPath(x) || isSignalsPath(x) {
			return c.CheckSignalsAllowedCtx(ctx, p)
		}
	}
	return nil
}

// sameOrigin reports whether u has the scheme, user info, host and port of
// base (scheme and host compared case-insensitively) and no opaque part.
func sameOrigin(base, u *url.URL) bool {
	if u.Opaque != "" || !strings.EqualFold(u.Scheme, base.Scheme) || !strings.EqualFold(u.Host, base.Host) {
		return false
	}
	if (u.User == nil) != (base.User == nil) {
		return false
	}
	return u.User == nil || u.User.String() == base.User.String()
}

// isSignalsURLPath reports whether an escaped URL path, once percent-decoded
// and compared case-insensitively, is /v1/signals or starts with
// /v1/signals/.
func isSignalsURLPath(escaped string) bool {
	p, err := url.PathUnescape(escaped)
	if err != nil {
		p = lenientUnescape(escaped)
	}
	p = strings.ToLower(p)
	return p == signalsPrefix || strings.HasPrefix(p, signalsPrefix+"/")
}
