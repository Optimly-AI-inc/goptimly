package goptimly

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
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

func TestQuery(t *testing.T) {
	var got struct{ q string }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.q = r.URL.Query().Get("q")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
	}))
	defer srv.Close()
	// Use a custom client and rewrite the request URL via RoundTripper.
	client := &http.Client{Transport: roundTripTo(srv.URL)}
	out, err := Query(context.Background(), client, "stripe")
	if err != nil {
		t.Fatal(err)
	}
	if got.q != "stripe" {
		t.Fatalf("q = %q", got.q)
	}
	if out == nil {
		t.Fatal("nil output")
	}
}

type rewriteRT struct{ target string }

func (r rewriteRT) RoundTrip(req *http.Request) (*http.Response, error) {
	req.URL.Scheme = "http"
	req.URL.Host = strings.TrimPrefix(r.target, "http://")
	return http.DefaultTransport.RoundTrip(req)
}

func roundTripTo(target string) http.RoundTripper { return rewriteRT{target: target} }

func TestQueryByUUIDAndSlug(t *testing.T) {
	var saw []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		saw = append(saw, r.URL.RawQuery)
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
	}))
	defer srv.Close()
	if _, err := QueryByUUID(context.Background(), &http.Client{Transport: roundTripTo(srv.URL)}, "00000000-0000-4000-8000-000000000001"); err != nil {
		t.Fatal(err)
	}
	if _, err := QueryBySlug(context.Background(), &http.Client{Transport: roundTripTo(srv.URL)}, "stripe"); err != nil {
		t.Fatal(err)
	}
	if len(saw) != 2 || !strings.Contains(saw[0], "id=00000000-0000-4000-8000-000000000001") || saw[1] != "slug=stripe" {
		t.Fatalf("queries = %v", saw)
	}
}

func TestGetBrandJSONAndLLMS(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.Path)
		if strings.HasSuffix(r.URL.Path, ".json") {
			_ = json.NewEncoder(w).Encode(map[string]any{"slug": "stripe"})
		} else {
			_, _ = io.WriteString(w, "# stripe\n")
		}
	}))
	defer srv.Close()
	c := &http.Client{Transport: roundTripTo(srv.URL)}
	if _, err := GetBrandJSON(context.Background(), c, "stripe"); err != nil { t.Fatal(err) }
	if _, err := GetBrandLLMSTxt(context.Background(), c, "stripe"); err != nil { t.Fatal(err) }
	if _, err := GetBrandCommLLMSTxt(context.Background(), c); err != nil { t.Fatal(err) }
	if len(seen) != 3 { t.Fatalf("seen %v", seen) }
	if !strings.HasSuffix(seen[0], "/brand/stripe.json") || !strings.HasSuffix(seen[1], "/brand/stripe/llms.txt") || !strings.HasSuffix(seen[2], "/brandcomm/llms.txt") {
		t.Fatalf("seen %v", seen)
	}
}

func TestBrandComm(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method == http.MethodPost {
			_ = r.ParseForm()
			if r.FormValue("b") == "" && r.FormValue("token") == "" { t.Fatal("missing credential") }
			if r.FormValue("m") == "" { t.Fatal("missing message") }
		}
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
		} else {
			w.WriteHeader(http.StatusOK)
		}
		_, _ = io.WriteString(w, fmt.Sprintf("%s\n%s\n", `{"token":"bc_test","url":"https://optimly.ai/brandcomm?token=bc_test"}`, `{"id":"m1","message":"Hi"}`))
	}))
	defer srv.Close()
	c := &http.Client{Transport: roundTripTo(srv.URL)}
	created, err := CreateBrandComm(context.Background(), c, "id", "Hi")
	if err != nil { t.Fatal(err) }
	if created.Token != "bc_test" || len(created.Messages) != 1 { t.Fatalf("created=%+v", created) }
	if _, err := GetBrandComm(context.Background(), c, "bc_test"); err != nil { t.Fatal(err) }
	if _, err := PostBrandComm(context.Background(), c, "bc_test", "Reply", nil); err != nil { t.Fatal(err) }
	if calls != 3 { t.Fatalf("calls=%d", calls) }
}
