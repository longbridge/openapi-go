// Package testjwt holds synthetic access tokens shared by the tests of the
// Hong Kong signal restriction. The tokens are unsigned and carry no
// credentials.
package testjwt

import "encoding/base64"

// Token builds an unsigned JWT whose payload segment is payload encoded with
// base64url without padding.
func Token(payload string) string {
	return seg(`{"alg":"none"}`) + "." + seg(payload) + ".sig"
}

// StdPaddedToken builds an unsigned JWT whose payload segment is payload
// encoded with the standard base64 alphabet, padding included.
func StdPaddedToken(payload string) string {
	return seg(`{"alg":"none"}`) + "." + base64.StdEncoding.EncodeToString([]byte(payload)) + ".sig"
}

func seg(s string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(s))
}

// StdPaddedFiller is a claim whose standard base64 encoding contains '/' and
// whose payload length needs padding, so StdPaddedToken really exercises the
// standard alphabet and padding.
const StdPaddedFiller = `"x":"????"`

// Refused are tokens of Longbridge Hong Kong accounts, by case name: Hong
// Kong channels, and paper-trading channels on the "longbridge" app.
func Refused() map[string]string {
	return map[string]string{
		"ac lb":                   Token(`{"ac":"lb"}`),
		"ac lb_hk":                Token(`{"ac":"lb_hk"}`),
		"ac LB":                   Token(`{"ac":"LB"}`),
		"ac padded Lb_HK":         Token(`{"ac":" Lb_HK "}`),
		"sub account_channel":     Token(`{"sub":"{\"account_channel\":\"lb_hk\"}"}`),
		"top-level channel":       Token(`{"account_channel":"lb"}`),
		"no channel":              Token(`{"sub":"{\"member_id\":1}"}`),
		"non-JWT":                 "plain_access_token",
		"std padded payload lb":   StdPaddedToken(`{"ac":"lb",` + StdPaddedFiller + `}`),
		"hk_m_ prefixed token lb": "hk_m_" + Token(`{"ac":"lb"}`),
		"hk paper trading (sub)":  Token(`{"sub":"{\"account_channel\":\"lb_papertrading\",\"app_id\":\"longbridge\"}"}`),
		"hk paper trading mixed case": Token(
			`{"sub":"{\"account_channel\":\"LB_PaperTrading\",\"app_id\":\" Longbridge \"}"}`),
		"hk paper trading top-level app_id": Token(`{"ac":"lb_papertrading","app_id":"longbridge"}`),
		"hk paper trading sub app_id wins":  Token(`{"sub":"{\"account_channel\":\"lb_papertrading\",\"app_id\":\"longbridge\"}","app_id":"longbridge_sg"}`),
	}
}

// Allowed are tokens of accounts outside Hong Kong, by case name, including
// paper-trading tokens of other apps or naming no app id.
func Allowed() map[string]string {
	return map[string]string{
		"lb_sg":            Token(`{"ac":"lb_sg"}`),
		"lbsg":             Token(`{"ac":"lbsg"}`),
		"lbus":             Token(`{"ac":"lbus"}`),
		"lb_us":            Token(`{"ac":"lb_us"}`),
		"us_lb_apex":       Token(`{"ac":"us_lb_apex"}`),
		"lb_papertrading":  Token(`{"ac":"lb_papertrading"}`),
		"sg paper trading": Token(`{"sub":"{\"account_channel\":\"lb_papertrading\",\"app_id\":\"longbridge_sg\"}"}`),
		"sg paper trading sub app_id wins": Token(
			`{"sub":"{\"account_channel\":\"lb_papertrading\",\"app_id\":\"longbridge_sg\"}","app_id":"longbridge"}`),
		"lb_sg on longbridge app":  Token(`{"sub":"{\"account_channel\":\"lb_sg\",\"app_id\":\"longbridge\"}"}`),
		"std padded payload lb_sg": StdPaddedToken(`{"ac":"lb_sg",` + StdPaddedFiller + `}`),
		"hk_m_ prefixed lb_sg":     "hk_m_" + Token(`{"ac":"lb_sg"}`),
	}
}

// RefusedPaths are request paths that must be treated as signal API paths.
func RefusedPaths() []string {
	return []string{
		"/v1/signals",
		"/v1/./signals",
		"//v1/signals",
		"/v1/signals/",
		"/v1/%73ignals",
		"/v1/signals?x=1",
		"/v1/signals/abc",
		"/v1/signals/x%2F..%2F..",
		"/v1%2Fsignals",
		"/v1/signals%2F",
		"/v1%5Csignals",
		`/v1\signals`,
		"/v1/sig\tnals",
		"/V1/SIGNALS",
		"/v1/signals;x=1",
	}
}

// AllowedPaths are request paths that are not signal API paths.
func AllowedPaths() []string {
	return []string{
		"/v1/signalsx",
		"/v2/signals",
		"/v1/quote/signals",
		"/v1/security_facts?q=signals",
	}
}
