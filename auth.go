package tyefaturam

import (
	"context"
	"net/http"
)

// SignInRequest is the body for POST /api/auth/signin.
type SignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// SignInResult wraps the outcome of a SignIn call.
//
// The API documentation states the access token and refresh token are
// returned via response headers without naming them; verified against the
// production gateway, they are returned as X-Access-Token and
// X-Refresh-Token, and the access token must be sent back on subsequent
// requests as "Authorization: Bearer <token>" (Client's default). The JSON
// body is a bare integer, the token's expiry in seconds. Headers always
// contains the full, raw response header set as a fallback in case a
// different account type returns different header names.
type SignInResult struct {
	ExpiresIn    int
	AccessToken  string
	RefreshToken string
	Headers      http.Header
}

// candidateAccessTokenHeaders is checked in order; X-Access-Token is the
// confirmed header, the rest are fallbacks for other account types.
var candidateAccessTokenHeaders = []string{
	"X-Access-Token",
	"Authorization",
	"Access-Token",
	"Accesstoken",
	"Token",
}

// candidateRefreshTokenHeaders is checked in order; X-Refresh-Token is the
// confirmed header, the rest are fallbacks for other account types.
var candidateRefreshTokenHeaders = []string{
	"X-Refresh-Token",
	"Refresh-Token",
	"Refreshtoken",
}

// SignIn authenticates an individual (Bireysel Kullanıcı) API user and
// returns the token information found in the response. On success it also
// stores the detected access token on the Client for use by subsequent
// authenticated calls; use SetAccessToken to override if header detection
// picked the wrong value.
func (c *Client) SignIn(ctx context.Context, email, password string) (*SignInResult, error) {
	var expiresIn int
	res, _, err := c.do(ctx, "POST", "/api/auth/signin", SignInRequest{Email: email, Password: password}, &expiresIn, unauthed(nil))
	if err != nil {
		return nil, err
	}

	result := &SignInResult{
		ExpiresIn: expiresIn,
		Headers:   res.Header,
	}
	for _, h := range candidateAccessTokenHeaders {
		if v := res.Header.Get(h); v != "" {
			result.AccessToken = v
			break
		}
	}
	for _, h := range candidateRefreshTokenHeaders {
		if v := res.Header.Get(h); v != "" {
			result.RefreshToken = v
			break
		}
	}

	if result.AccessToken != "" {
		c.SetAccessToken(stripBearerPrefix(result.AccessToken))
	}

	return result, nil
}

func stripBearerPrefix(token string) string {
	const prefix = "Bearer "
	if len(token) > len(prefix) && token[:len(prefix)] == prefix {
		return token[len(prefix):]
	}
	return token
}
