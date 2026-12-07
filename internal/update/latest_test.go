package update

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestLatest proves F019-FR-002, research R-02 and SC-005: the latest
// release is read from the redirect of /releases/latest, which is never
// followed, and only a vX.Y.Z tag of the same repository is accepted.
func TestLatest(t *testing.T) {
	var location string
	var status int
	mux := http.NewServeMux()
	server := httptest.NewTLSServer(mux)
	defer server.Close()
	mux.HandleFunc("/owner/repo/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		if location != "" {
			w.Header().Set("Location", location)
		}
		w.WriteHeader(status)
	})
	mux.HandleFunc("/owner/repo/releases/tag/", func(http.ResponseWriter, *http.Request) {
		t.Error("the tag page was requested")
	})
	src := testSource(t, server)
	repo := server.URL + "/owner/repo"

	location, status = repo+"/releases/tag/v0.7.0", http.StatusFound
	if v, err := Latest(context.Background(), src); err != nil || v != (Version{0, 7, 0}) {
		t.Fatalf("Latest = %v, %v", v, err)
	}

	hostile := []struct {
		name     string
		location string
		status   int
	}{
		{"no redirect", "", http.StatusOK},
		{"not found", "", http.StatusNotFound},
		{"another host", "https://example.invalid/owner/repo/releases/tag/v9.9.9", http.StatusFound},
		{"another repository", server.URL + "/other/repo/releases/tag/v9.9.9", http.StatusFound},
		{"pre-release tag", repo + "/releases/tag/v0.7.0-rc1", http.StatusFound},
		{"escape in tag", repo + "/releases/tag/v0.7.0\x1b[31m", http.StatusFound},
		{"encoded escape", repo + "/releases/tag/v0.7.0%1b[31m", http.StatusFound},
		{"long location", repo + "/releases/tag/v" + strings.Repeat("9", 10<<10), http.StatusFound},
	}
	for _, c := range hostile {
		location, status = c.location, c.status
		_, err := Latest(context.Background(), src)
		// Go's transport may itself reject a malformed header: that is a
		// network failure, and its text is cleaned like any other.
		var e *Error
		if !errors.As(err, &e) || (e.Reason != ReleaseUnknown && e.Reason != NetworkFailed) {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if !printable(e.Detail) || len(e.Detail) > 200+len("cannot reach the releases: ") {
			t.Errorf("%s: detail not cleaned: %q", c.name, e.Detail)
		}
	}

	server.Close()
	var e *Error
	if _, err := Latest(context.Background(), src); !errors.As(err, &e) || e.Reason != NetworkFailed {
		t.Fatalf("server down: %v", err)
	}
}

func printable(s string) bool {
	for _, r := range s {
		if r < 0x20 || r > 0x7e {
			return false
		}
	}
	return true
}
