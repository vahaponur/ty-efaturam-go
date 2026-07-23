// Package tyefaturam is an unofficial Go client for the Trendyol E-Faturam
// OpenAPI (https://developers.trendyolefaturam.com/OpenApi/trendyol-e-faturam-entegrasyon-dokumani).
package tyefaturam

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Known gateway base URLs.
const (
	StageBaseURL = "https://stage-apigateway.trendyolefaturam.com"
	ProdBaseURL  = "https://apigateway.trendyolecozum.com"
)

// Client is a Trendyol E-Faturam API client.
//
// By default Client sends the access token back as "Authorization: Bearer
// <token>", which is what the production gateway expects (confirmed against
// a live account; SignIn itself returns the token via the X-Access-Token
// response header, undocumented in the OpenAPI spec). If your account
// behaves differently, inspect SignInResult.Headers after calling SignIn
// and use SetAccessToken / WithAuthHeader to adapt.
type Client struct {
	baseURL     string
	httpClient  *http.Client
	accessToken string
	authHeader  string
	authScheme  string
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient overrides the default http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// WithBaseURL overrides the gateway base URL (defaults to StageBaseURL).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithAccessToken pre-seeds the client with an already known access token.
func WithAccessToken(token string) Option {
	return func(c *Client) { c.accessToken = token }
}

// WithAuthHeader overrides the header name and scheme prefix used to send
// the access token (defaults to "Authorization" / "Bearer"). Pass an empty
// scheme if the header should carry the raw token with no prefix.
func WithAuthHeader(header, scheme string) Option {
	return func(c *Client) {
		c.authHeader = header
		c.authScheme = scheme
	}
}

// New creates a new Trendyol E-Faturam client. By default it targets the
// stage (test) gateway; pass WithBaseURL(ProdBaseURL) for production.
func New(opts ...Option) *Client {
	c := &Client{
		baseURL:    StageBaseURL,
		httpClient: http.DefaultClient,
		authHeader: "Authorization",
		authScheme: "Bearer",
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// SetAccessToken updates the token attached to subsequent authenticated requests.
func (c *Client) SetAccessToken(token string) {
	c.accessToken = token
}

// AccessToken returns the token currently attached to requests.
func (c *Client) AccessToken() string {
	return c.accessToken
}

// APIError represents a non-2xx response from the API.
type APIError struct {
	StatusCode int
	Body       []byte
	Path       string
	Method     string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("tyefaturam: %s %s: unexpected status %d: %s", e.Method, e.Path, e.StatusCode, string(e.Body))
}

type requestOptions struct {
	query      url.Values
	authorized bool
	// accept overrides the Accept header; defaults to "application/json".
	accept string
}

func (c *Client) newRequest(ctx context.Context, method, path string, body any, opts requestOptions) (*http.Request, error) {
	fullURL := c.baseURL + path
	if len(opts.query) > 0 {
		fullURL += "?" + opts.query.Encode()
	}

	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("tyefaturam: encode request body: %w", err)
		}
		reader = bytes.NewReader(buf)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, reader)
	if err != nil {
		return nil, err
	}
	accept := opts.accept
	if accept == "" {
		accept = "application/json"
	}
	req.Header.Set("Accept", accept)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if opts.authorized && c.accessToken != "" {
		value := c.accessToken
		if c.authScheme != "" {
			value = c.authScheme + " " + value
		}
		req.Header.Set(c.authHeader, value)
	}
	return req, nil
}

// do executes a JSON request and decodes the response body into out (if non-nil).
func (c *Client) do(ctx context.Context, method, path string, body, out any, opts requestOptions) (*http.Response, []byte, error) {
	req, err := c.newRequest(ctx, method, path, body, opts)
	if err != nil {
		return nil, nil, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("tyefaturam: %s %s: %w", method, path, err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return res, nil, fmt.Errorf("tyefaturam: %s %s: read response: %w", method, path, err)
	}

	if res.StatusCode >= 400 {
		return res, raw, &APIError{StatusCode: res.StatusCode, Body: raw, Path: path, Method: method}
	}

	if out != nil && len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			// A 2xx response that fails to decode still represents a
			// successful, possibly side-effecting server operation (e.g. an
			// invoice was created) — include the raw body so callers aren't
			// left unable to find what was actually created/returned.
			return res, raw, fmt.Errorf("tyefaturam: %s %s: decode response: %w (raw body: %s)", method, path, err, raw)
		}
	}

	return res, raw, nil
}

// doText executes a request whose successful response is a raw text/plain
// body (as opposed to a JSON-encoded string), used by the download-url
// endpoints.
func (c *Client) doText(ctx context.Context, method, path string, body any, opts requestOptions) (string, error) {
	opts.accept = "text/plain"
	req, err := c.newRequest(ctx, method, path, body, opts)
	if err != nil {
		return "", err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("tyefaturam: %s %s: %w", method, path, err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return "", fmt.Errorf("tyefaturam: %s %s: read response: %w", method, path, err)
	}

	if res.StatusCode >= 400 {
		return "", &APIError{StatusCode: res.StatusCode, Body: raw, Path: path, Method: method}
	}

	return strings.TrimSpace(string(raw)), nil
}

func authed(q url.Values) requestOptions {
	return requestOptions{query: q, authorized: true}
}

func unauthed(q url.Values) requestOptions {
	return requestOptions{query: q, authorized: false}
}
