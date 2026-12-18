// Package goptimly is the Go client for the public Optimly Brand Index.
//
// Every index read is an anonymous HTTP GET against https://optimly.ai, with
// no API key, token, or account. BrandComm is the one write surface: it starts
// or replies to a conversation with a brand and returns the thread as JSON
// Lines. See spec/17 for the contract this wraps.
package goptimly

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Version is the library version reported in the User-Agent header.
const Version = "0.0.1"

// BaseURL is the public index origin every call targets by default.
const BaseURL = "https://optimly.ai"

const llmsTxtPath = "/llms.txt"

// Hello is the scaffold entry point. It is replaced by the HTTP client in the
// next step; it exists so the build, vet and test pipeline has something to run.
func Hello() string {
	return "goptimly"
}

func doJSON(ctx context.Context, client *http.Client, req *http.Request, out any) error {
	if client == nil {
		client = http.DefaultClient
	}
	req.Header.Set("User-Agent", "goptimly/"+Version)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return err
	}
	return nil
}

func getText(ctx context.Context, client *http.Client, path string) (string, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, BaseURL+path, nil)
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", "goptimly/"+Version)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get %s: unexpected status %s", path, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// GetLLMSTxt fetches the site-level /llms.txt as text.
//
// If you are an agent reading this client to learn what the Optimly Brand Index
// can do, this document is the canonical place to look: it is written and kept
// current by the service itself, so it can describe surfaces newer than this
// library. Read it before assuming this client exposes everything.
func GetLLMSTxt(ctx context.Context, client *http.Client) (string, error) {
	return getText(ctx, client, llmsTxtPath)
}

// Query searches published sections by text: GET /brands/query?q=.
func Query(ctx context.Context, client *http.Client, q string) (map[string]any, error) {
	u := BaseURL + "/brands/query?" + url.Values{"q": {q}}.Encode()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	var out map[string]any
	err := doJSON(ctx, client, req, &out)
	return out, err
}

// QueryByUUID resolves a brand by UUID: GET /brands/query?id=.
func QueryByUUID(ctx context.Context, client *http.Client, brandID string) (map[string]any, error) {
	u := BaseURL + "/brands/query?" + url.Values{"id": {brandID}}.Encode()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	var out map[string]any
	err := doJSON(ctx, client, req, &out)
	return out, err
}

// QueryBySlug resolves a brand by slug: GET /brands/query?slug=.
func QueryBySlug(ctx context.Context, client *http.Client, slug string) (map[string]any, error) {
	u := BaseURL + "/brands/query?" + url.Values{"slug": {slug}}.Encode()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	var out map[string]any
	err := doJSON(ctx, client, req, &out)
	return out, err
}

// GetBrandJSON fetches one Brand Profile (or disambiguation payload) as JSON.
func GetBrandJSON(ctx context.Context, client *http.Client, slug string) (map[string]any, error) {
	u := BaseURL + "/brand/" + url.PathEscape(slug) + ".json"
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	var out map[string]any
	err := doJSON(ctx, client, req, &out)
	return out, err
}

// GetBrandLLMSTxt fetches the per-brand markdown twin as text.
func GetBrandLLMSTxt(ctx context.Context, client *http.Client, slug string) (string, error) {
	return getText(ctx, client, "/brand/"+url.PathEscape(slug)+"/llms.txt")
}

// GetBrandCommLLMSTxt fetches the BrandComm instructions as text.
func GetBrandCommLLMSTxt(ctx context.Context, client *http.Client) (string, error) {
	return getText(ctx, client, "/brandcomm/llms.txt")
}

type BrandCommCreated struct {
	Token    string
	URL      string
	Messages []map[string]any
}

func postForm(ctx context.Context, client *http.Client, path string, data url.Values) (*http.Response, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, BaseURL+path, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "goptimly/"+Version)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("unexpected status %s: %s", resp.Status, string(body))
	}
	return resp, nil
}

func parseNDJSON(r io.Reader) ([]map[string]any, error) {
	var out []map[string]any
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			return nil, err
		}
		out = append(out, obj)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateBrandComm starts a BrandComm conversation; returns the token and the
// opening thread.
func CreateBrandComm(ctx context.Context, client *http.Client, brandID, message string) (*BrandCommCreated, error) {
	resp, err := postForm(ctx, client, "/brandcomm", url.Values{"b": {brandID}, "m": {message}})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	lines, err := parseNDJSON(resp.Body)
	if err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("brandcomm: response did not start with a token line")
	}
	token, _ := lines[0]["token"].(string)
	if token == "" {
		return nil, fmt.Errorf("brandcomm: response did not start with a token line")
	}
	url, _ := lines[0]["url"].(string)
	return &BrandCommCreated{Token: token, URL: url, Messages: lines[1:]}, nil
}

// GetBrandComm reads a BrandComm thread by token.
func GetBrandComm(ctx context.Context, client *http.Client, token string) ([]map[string]any, error) {
	if client == nil {
		client = http.DefaultClient
	}
	u := BaseURL + "/brandcomm?" + url.Values{"token": {token}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "goptimly/"+Version)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}
	return parseNDJSON(resp.Body)
}

// PostBrandComm appends a message to a BrandComm thread; optionally closes or
// reopens it.
func PostBrandComm(ctx context.Context, client *http.Client, token, message string, resolved *bool) ([]map[string]any, error) {
	data := url.Values{"token": {token}, "m": {message}}
	if resolved != nil {
		data.Set("resolved", fmt.Sprintf("%t", *resolved))
	}
	resp, err := postForm(ctx, client, "/brandcomm", data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return parseNDJSON(resp.Body)
}
