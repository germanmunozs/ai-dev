package advise

import (
	"slices"
	"strings"
	"testing"
)

// F016-FR-005, research R-07.
func TestHosting(t *testing.T) {
	for url, want := range map[string]string{
		"https://github.com/x/y.git":        "github",
		"git@github.com:x/y.git":            "github",
		"ssh://git@github.com:22/x/y":       "github",
		"https://GitHub.com/x/y":            "github",
		"https://gitlab.com/x/y":            "gitlab",
		"git@gitlab.com:x/y.git":            "gitlab",
		"https://bitbucket.org/x/y":         "bitbucket",
		"https://github.com.evil.example/x": "other",
		"https://api.github.com/x":          "other",
		"https://example.com/x":             "other",
		"/srv/git/project.git":              "other",
		"../sibling":                        "other",
		"file:///srv/git/x":                 "other",
	} {
		got := Hosting([]Remote{{Name: "origin", URL: url}})
		if len(got) != 1 || got[0].ID != "git.hosting" || got[0].Value != want || got[0].Remote != "origin" {
			t.Errorf("%s: %+v, want %s", url, got, want)
		}
	}
}

// SC-011: no part of a credential URL survives in any output.
func TestHostingDropsCredentials(t *testing.T) {
	remotes := []Remote{
		{Name: "origin", URL: "https://user:secret123@github.com/x/y.git"},
		{Name: "token", URL: "https://token123@github.com/x"},
		{Name: "app", URL: "https://x-access-token:ghp_abc@github.com/x"},
	}
	for _, s := range Hosting(remotes) {
		if s.Value != "github" {
			t.Fatalf("hosting %+v", s)
		}
	}
	report := Evaluate(tree(map[string]string{".git/": ""}), builtin(), remotes, Filters{})
	outputs := [][]byte{EncodeReportJSON(report), RenderReportText(report, identity)}
	for _, out := range outputs {
		for _, secret := range []string{"user:", "secret123", "token123", "x-access-token", "ghp_abc", "/x/y"} {
			if strings.Contains(string(out), secret) {
				t.Fatalf("output contains %q:\n%s", secret, out)
			}
		}
	}
}

func TestHostingRemoteNames(t *testing.T) {
	long := strings.Repeat("a", 65)
	got := Hosting([]Remote{
		{Name: long, URL: "https://github.com/x"},
		{Name: "bad name;rm", URL: "https://gitlab.com/x"},
		{Name: "up.stream_1-x", URL: "https://bitbucket.org/x"},
	})
	if len(got) != 3 {
		t.Fatalf("%+v", got)
	}
	names := map[string]string{}
	for _, s := range got {
		names[s.Value] = s.Remote
	}
	if names["github"] != "" || names["gitlab"] != "" || names["bitbucket"] != "up.stream_1-x" {
		t.Fatalf("names %+v", names)
	}
	// Sorted and deterministic.
	again := Hosting([]Remote{
		{Name: "up.stream_1-x", URL: "https://bitbucket.org/x"},
		{Name: "bad name;rm", URL: "https://gitlab.com/x"},
		{Name: long, URL: "https://github.com/x"},
	})
	if !slices.Equal(got, again) {
		t.Fatalf("order depends on input: %+v %+v", got, again)
	}
}

func TestParseRemotes(t *testing.T) {
	out := "remote.origin.url https://github.com/x/y.git\nremote.my.fork.url git@gitlab.com:a/b.git\n\nnot a remote line\n"
	got := ParseRemotes(out)
	want := []Remote{{Name: "origin", URL: "https://github.com/x/y.git"}, {Name: "my.fork", URL: "git@gitlab.com:a/b.git"}}
	if !slices.Equal(got, want) {
		t.Fatalf("%+v", got)
	}
}
