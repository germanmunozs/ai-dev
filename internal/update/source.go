package update

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
)

// Body limits (research R-04).
const (
	sumsLimit    = 64 << 10
	archiveLimit = 128 << 20
	maxRedirects = 5
)

var errTooLarge = errors.New("response larger than its limit")

// Source is where releases come from. The build uses DefaultSource; only
// tests build another, so no environment value can redirect an update
// (F019-FR-002, research R-03).
type Source struct {
	RepoURL  string
	Hosts    []string
	follow   *http.Client
	noFollow *http.Client
}

// DefaultSource is the official repository on GitHub, with the hosts GitHub
// serves release assets from.
func DefaultSource() *Source {
	return NewSource("https://github.com/germanmunozs/ai-dev",
		[]string{"github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com"}, nil)
}

// NewSource builds a source from base's transport (the default transport,
// with the environment's proxy, when base is nil). The clients keep no
// cookies and follow redirects only within the allowed hosts.
func NewSource(repoURL string, hosts []string, base *http.Client) *Source {
	var transport http.RoundTripper = http.DefaultTransport
	if base != nil && base.Transport != nil {
		transport = base.Transport
	}
	s := &Source{RepoURL: repoURL, Hosts: hosts}
	s.follow = &http.Client{Transport: transport, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > maxRedirects {
			return fmt.Errorf("more than %d redirects", maxRedirects)
		}
		return s.allowed(req.URL)
	}}
	s.noFollow = &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return s
}

// allowed accepts only HTTPS URLs on the source's hosts. The error names the
// host, never the path or query.
func (s *Source) allowed(u *url.URL) error {
	if u.Scheme != "https" {
		return fmt.Errorf("refused a %s URL to host %q", u.Scheme, u.Host)
	}
	if !slices.Contains(s.Hosts, u.Host) {
		return fmt.Errorf("refused host %q", u.Host)
	}
	return nil
}

// request sends a GET with a fixed user agent and nothing else that could
// identify the person, the machine or the project (F019-FR-018).
func (s *Source) request(ctx context.Context, client *http.Client, rawURL string) (*http.Response, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if err := s.allowed(u); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ai-dev")
	req.Header.Set("Accept", "*/*")
	resp, err := client.Do(req)
	// A *url.Error repeats the URL, whose path a redirect chose; keep only
	// the cause, which names at most the host.
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return nil, urlErr.Err
	}
	return resp, err
}

// head returns the status and the Location header of rawURL without
// following a redirect and without reading the body.
func (s *Source) head(ctx context.Context, rawURL string) (int, string, error) {
	resp, err := s.request(ctx, s.noFollow, rawURL)
	if err != nil {
		return 0, "", err
	}
	resp.Body.Close()
	return resp.StatusCode, resp.Header.Get("Location"), nil
}

// fetch returns the body of rawURL, following allowed redirects, if it is
// at most limit bytes.
func (s *Source) fetch(ctx context.Context, rawURL string, limit int64) ([]byte, error) {
	resp, err := s.ok(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, errTooLarge
	}
	if err := complete(ctx, resp, int64(len(body))); err != nil {
		return nil, err
	}
	return body, nil
}

// download copies the body of rawURL into dst, if it is at most limit bytes.
func (s *Source) download(ctx context.Context, rawURL string, dst *os.File, limit int64) error {
	resp, err := s.ok(ctx, rawURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	n, err := io.Copy(dst, io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return err
	}
	if n > limit {
		return errTooLarge
	}
	return complete(ctx, resp, n)
}

// complete reports a body cut by its time limit, or shorter than announced,
// as a failure even when reading it ended without an error.
func complete(ctx context.Context, resp *http.Response, n int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if resp.ContentLength >= 0 && n != resp.ContentLength {
		return fmt.Errorf("received %d of %d bytes", n, resp.ContentLength)
	}
	return nil
}

func (s *Source) ok(ctx context.Context, rawURL string) (*http.Response, error) {
	resp, err := s.request(ctx, s.follow, rawURL)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return resp, nil
}
