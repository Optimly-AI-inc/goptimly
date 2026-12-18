package goptimly

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestHello(t *testing.T) {
	if got := Hello(); got != "goptimly" {
		t.Fatalf("Hello() = %q, want %q", got, "goptimly")
	}
}

func TestBaseURLIsHTTPS(t *testing.T) {
	if BaseURL != "https://optimly.ai" {
		t.Fatalf("BaseURL = %q, want the public HTTPS origin", BaseURL)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGetLLMSTxtFetchesTheSiteDocument(t *testing.T) {
	var got *http.Request
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		got = r
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Body:       io.NopCloser(strings.NewReader("# Optimly llms.txt\n")),
		}, nil
	})}

	text, err := GetLLMSTxt(context.Background(), client)
	if err != nil {
		t.Fatalf("GetLLMSTxt() error = %v", err)
	}
	if text != "# Optimly llms.txt\n" {
		t.Fatalf("GetLLMSTxt() = %q", text)
	}
	if got == nil || got.URL.String() != "https://optimly.ai/llms.txt" {
		t.Fatalf("request URL = %v, want https://optimly.ai/llms.txt", got)
	}
	if got.Method != http.MethodGet {
		t.Fatalf("method = %s, want GET", got.Method)
	}
	if ua := got.Header.Get("User-Agent"); !strings.HasPrefix(ua, "goptimly/") {
		t.Fatalf("User-Agent = %q, want goptimly/...", ua)
	}
}

func TestGetLLMSTxtReturnsErrorOnNon200(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusServiceUnavailable,
			Status:     "503 Service Unavailable",
			Body:       io.NopCloser(strings.NewReader("")),
		}, nil
	})}
	if _, err := GetLLMSTxt(context.Background(), client); err == nil {
		t.Fatal("expected an error on a non-200 response")
	}
}
