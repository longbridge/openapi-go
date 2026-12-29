package http

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
)

// AccountChannelCtx returns the account channel (e.g. "lb") of the current
// session, read from the access token's JWT payload without verifying it. It
// returns "lb" for a JWT that carries no channel and "" when the token is not
// a decodable JWT; an error is
// returned only when an OAuth session cannot obtain its token.
func (c *Client) AccountChannelCtx(ctx context.Context) (string, error) {
	token, err := c.accessTokenCtx(ctx)
	if err != nil {
		return "", err
	}
	return accountChannelFromToken(token), nil
}

// AppIDCtx returns the app id (e.g. "longbridge") the current session's
// access token was issued to, read from its JWT payload without verifying it,
// the same way AccountChannelCtx reads the account channel: "app_id" inside
// the "sub" claim (a nested JSON string, as in OAuth tokens), else a
// top-level "app_id" claim, surrounding spaces trimmed. It returns "" when
// the token names no app id (as API-key tokens do) or is not a decodable JWT;
// an error is returned only when an OAuth session cannot obtain its token.
func (c *Client) AppIDCtx(ctx context.Context) (string, error) {
	token, err := c.accessTokenCtx(ctx)
	if err != nil {
		return "", err
	}
	return appIDFromToken(token), nil
}

// accessTokenCtx returns the access token of the current session: the OAuth
// client's token when one is configured, the static access token otherwise.
func (c *Client) accessTokenCtx(ctx context.Context) (string, error) {
	if c.opts.OAuthClient != nil {
		return c.opts.OAuthClient.AccessToken(ctx)
	}
	return c.opts.AccessToken, nil
}

// tokenClaims decodes the payload of a JWT access token without verifying it.
// It reports false when the token is not a decodable JWT. Region prefixes
// such as "us_m_" sit before the first '.', so they do not affect the
// payload.
func tokenClaims(token string) (map[string]interface{}, bool) {
	parts := strings.Split(strings.TrimSpace(stripBearerPrefix(token)), ".")
	if len(parts) != 3 {
		return nil, false
	}
	// Accept the standard alphabet as well as base64url, padded or not.
	seg := strings.NewReplacer("+", "-", "/", "_").Replace(strings.TrimRight(parts[1], "="))
	payload, err := base64.RawURLEncoding.DecodeString(seg)
	if err != nil {
		return nil, false
	}
	var claims map[string]interface{}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, false
	}
	return claims, true
}

// subjectClaims decodes the "sub" claim as a nested JSON object, returning
// nil when it is absent or not a JSON object.
func subjectClaims(claims map[string]interface{}) map[string]interface{} {
	sub := claimString(claims, "sub")
	if sub == "" {
		return nil
	}
	var subject map[string]interface{}
	if err := json.Unmarshal([]byte(sub), &subject); err != nil {
		return nil
	}
	return subject
}

// accountChannelFromToken reads the account channel from a JWT access token:
// the "ac" claim, or "account_channel" inside the "sub" claim (a nested JSON
// string), or a top-level "account_channel" claim, defaulting to "lb" (the
// Longbridge channel) when the payload decodes but names none. It returns ""
// when the token is not a decodable JWT.
func accountChannelFromToken(token string) string {
	claims, ok := tokenClaims(token)
	if !ok {
		return ""
	}
	if ch := claimString(claims, "ac"); ch != "" {
		return ch
	}
	if ch := claimString(subjectClaims(claims), "account_channel"); ch != "" {
		return ch
	}
	if ch := claimString(claims, "account_channel"); ch != "" {
		return ch
	}
	return defaultAccountChannel
}

// appIDFromToken reads the app id from a JWT access token: "app_id" inside
// the "sub" claim (a nested JSON string), or a top-level "app_id" claim. It
// returns "" when the token names none or is not a decodable JWT.
func appIDFromToken(token string) string {
	claims, ok := tokenClaims(token)
	if !ok {
		return ""
	}
	if id := claimString(subjectClaims(claims), "app_id"); id != "" {
		return id
	}
	return claimString(claims, "app_id")
}

// defaultAccountChannel is the channel of a JWT that names none, as in the
// Rust SDK and the MCP server.
const defaultAccountChannel = "lb"

// claimString returns claims[key] when it is a non-empty string.
func claimString(claims map[string]interface{}, key string) string {
	s, _ := claims[key].(string)
	return strings.TrimSpace(s)
}
