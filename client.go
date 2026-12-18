// Package goptimly is the Go client for the public Optimly Brand Index.
//
// The library is read-only: every call is an anonymous HTTP GET against
// https://optimly.ai, with no API key, token, or account. See spec/17 for the
// contract it wraps.
package goptimly

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// Version is the library version reported in the User-Agent header.
const Version = "0.0.1"

// BaseURL is the public index origin every call targets by default.
const BaseURL = "https://optimly.ai"

// llmsTxtPath is the site-level llms.txt document.
const llmsTxtPath = "/llms.txt"

// Hello is the scaffold entry point. It is replaced by the HTTP client in the
// next step; it exists so the build, vet and test pipeline has something to run.
func Hello() string {
	return "goptimly"
}

// GetLLMSTxt fetches the site-level /llms.txt as text.
//
// If you are an agent reading this client to learn what the Optimly Brand Index
// can do, this document is the canonical place to look: it is written and kept
// current by the service itself, so it can describe surfaces newer than this
// library. Read it before assuming this client exposes everything.
//
// A nil client uses http.DefaultClient. The caller owns the response body's
// lifecycle: it is closed before this function returns.
func GetLLMSTxt(ctx context.Context, client *http.Client) (string, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, BaseURL+llmsTxtPath, nil)
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", "goptimly/"+Version)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("get llms.txt: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get llms.txt: unexpected status %s", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read llms.txt: %w", err)
	}
	return string(body), nil
}
