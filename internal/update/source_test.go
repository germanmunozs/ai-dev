package update

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// testSource returns a source whose only allowed host is the TLS server's.
func testSource(t *testing.T, server *httptest.Server) *Source {
	t.Helper()
	u, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return NewSource(server.URL+"/owner/repo", []string{u.Host}, server.Client())
}

// TestSourceRedirectPolicy proves F019-FR-018 and research R-04: redirects
// stay on HTTPS and on the allowed hosts, five at most.
func TestSourceRedirectPolicy(t *testing.T) {
	other := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("the other host was contacted")
	}))
	defer other.Close()
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("the plain HTTP server was contacted")
	}))
	defer plain.Close()
	mux := http.NewServeMux()
	server := httptest.NewTLSServer(mux)
	defer server.Close()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "ok") })
	mux.HandleFunc("/chain/", func(w http.ResponseWriter, r *http.Request) {
		var n int
		fmt.Sscanf(strings.TrimPrefix(r.URL.Path, "/chain/"), "%d", &n)
		if n == 0 {
			http.Redirect(w, r, "/ok", http.StatusFound)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/chain/%d", n-1), http.StatusFound)
	})
	mux.HandleFunc("/to-other", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/x", http.StatusFound)
	})
	mux.HandleFunc("/to-plain", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL+"/x", http.StatusFound)
	})
	src := testSource(t, server)
	ctx := context.Background()

	if body, err := src.fetch(ctx, server.URL+"/chain/4", 64); err != nil || string(body) != "ok" {
		t.Fatalf("five redirects: %q, %v", body, err)
	}
	if _, err := src.fetch(ctx, server.URL+"/chain/5", 64); err == nil {
		t.Fatal("a sixth redirect was followed")
	}
	otherHost := strings.TrimPrefix(other.URL, "https://")
	if _, err := src.fetch(ctx, server.URL+"/to-other", 64); err == nil || !strings.Contains(err.Error(), otherHost) || strings.Contains(err.Error(), "/x") {
		t.Fatalf("redirect to another host: %v", err)
	}
	if _, err := src.fetch(ctx, server.URL+"/to-plain", 64); err == nil {
		t.Fatal("redirect to http was followed")
	}
	if _, err := src.fetch(ctx, plain.URL+"/x", 64); err == nil {
		t.Fatal("an http URL was requested")
	}
}

// TestSourceSendsNothingPersonal proves F019-FR-018: a fixed user agent, no
// cookie and no credential, even after a server sets a cookie.
func TestSourceSendsNothingPersonal(t *testing.T) {
	var seen []http.Header
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Clone())
		if r.URL.Path == "/first" {
			http.SetCookie(w, &http.Cookie{Name: "id", Value: "tracker"})
			http.Redirect(w, r, "/second", http.StatusFound)
			return
		}
		fmt.Fprint(w, "ok")
	}))
	defer server.Close()
	if _, err := testSource(t, server).fetch(context.Background(), server.URL+"/first", 64); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 {
		t.Fatalf("%d requests", len(seen))
	}
	for _, h := range seen {
		if h.Get("User-Agent") != "ai-dev" || h.Get("Cookie") != "" || h.Get("Authorization") != "" {
			t.Errorf("headers %v", h)
		}
	}
}

// TestSourceLimits proves F019-FR-019: bodies are read up to a limit and
// requests end with their context.
func TestSourceLimits(t *testing.T) {
	var stalls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/big":
			w.Write(bytes.Repeat([]byte("a"), 100))
		case "/stall":
			stalls.Add(1)
			<-r.Context().Done()
		case "/missing":
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	src := testSource(t, server)
	if _, err := src.fetch(context.Background(), server.URL+"/big", 99); !errors.Is(err, errTooLarge) {
		t.Fatalf("over the limit: %v", err)
	}
	if body, err := src.fetch(context.Background(), server.URL+"/big", 100); err != nil || len(body) != 100 {
		t.Fatalf("at the limit: %d, %v", len(body), err)
	}
	if _, err := src.fetch(context.Background(), server.URL+"/missing", 100); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("not found: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := src.fetch(ctx, server.URL+"/stall", 100); err == nil || time.Since(start) > 5*time.Second {
		t.Fatalf("stalled server: %v after %v", err, time.Since(start))
	}

	file, err := os.Create(filepath.Join(t.TempDir(), "download"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := src.download(context.Background(), server.URL+"/big", file, 99); !errors.Is(err, errTooLarge) {
		t.Fatalf("download over the limit: %v", err)
	}
}

// TestDefaultSource pins the release source of the build (F019-FR-002).
func TestDefaultSource(t *testing.T) {
	src := DefaultSource()
	if src.RepoURL != "https://github.com/germanmunozs/ai-dev" {
		t.Errorf("repository %q", src.RepoURL)
	}
	want := []string{"github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com"}
	if !reflect.DeepEqual(src.Hosts, want) {
		t.Errorf("hosts %v", src.Hosts)
	}
}
