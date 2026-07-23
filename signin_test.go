//go:build integration

// This file makes a real network call against the production gateway and is
// therefore excluded from normal `go test ./...` runs via the "integration"
// build tag. Fill in .env (TY_EFATURAM_EMAIL / TY_EFATURAM_PASSWORD) and run:
//
//	go test -tags integration -run TestSignIn -v .
package tyefaturam_test

import (
	"bufio"
	"context"
	"os"
	"strings"
	"testing"
	"time"

	tyefaturam "github.com/vahaponur/ty-efaturam-go"
)

// loadDotEnv populates process environment variables from a .env file in
// the current directory, without overriding variables already set. Missing
// file, blank lines, and "#" comments are silently ignored.
func loadDotEnv(t *testing.T) {
	t.Helper()

	f, err := os.Open(".env")
	if err != nil {
		if !os.IsNotExist(err) {
			t.Fatalf("open .env: %v", err)
		}
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, alreadySet := os.LookupEnv(key); !alreadySet {
			os.Setenv(key, value)
		}
	}
}

// TestSignIn calls the real production signIn endpoint using credentials
// from the environment (see .env) and prints what came back so header
// detection (see auth.go) can be verified against a real account.
func TestSignIn(t *testing.T) {
	loadDotEnv(t)

	email := os.Getenv("TY_EFATURAM_EMAIL")
	password := os.Getenv("TY_EFATURAM_PASSWORD")
	if email == "" || password == "" {
		t.Skip("TY_EFATURAM_EMAIL / TY_EFATURAM_PASSWORD not set (see .env), skipping")
	}

	client := tyefaturam.New(tyefaturam.WithBaseURL(tyefaturam.ProdBaseURL))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := client.SignIn(ctx, email, password)
	if err != nil {
		t.Fatalf("SignIn: %v", err)
	}

	t.Logf("expiresIn=%d", result.ExpiresIn)
	t.Logf("detected accessToken=%q", result.AccessToken)
	t.Logf("detected refreshToken=%q", result.RefreshToken)
	t.Logf("raw response headers: %v", result.Headers)

	if result.AccessToken == "" {
		t.Error("no access token detected in any known header; inspect the logged raw headers above and update candidateAccessTokenHeaders in auth.go")
	}
	if client.AccessToken() == "" {
		t.Error("client.AccessToken() is empty after SignIn")
	}

	// End-to-end check: use the token SignIn attached to the client to call
	// a real authenticated endpoint.
	downloadURL, err := client.GetAllTaxpayersDownloadUrl(ctx)
	if err != nil {
		t.Fatalf("GetAllTaxpayersDownloadUrl (authenticated call): %v", err)
	}
	t.Logf("taxpayers download url: %s", downloadURL)
}
