package update

import (
	"context"
	"strings"
)

// Latest returns the newest published release, read from where GitHub
// redirects /releases/latest, as scripts/install.sh does: no API, no
// credential, and the redirect is not followed (research R-02).
func Latest(ctx context.Context, src *Source) (Version, error) {
	status, location, err := src.head(ctx, src.RepoURL+"/releases/latest")
	if err != nil {
		return Version{}, &Error{NetworkFailed, "cannot reach the releases: " + Clean(err.Error())}
	}
	unknown := &Error{ReleaseUnknown, "the latest release does not name a vX.Y.Z tag of the repository"}
	if status < 300 || status > 399 || len(location) > 1024 {
		return Version{}, unknown
	}
	tag, ok := strings.CutPrefix(location, src.RepoURL+"/releases/tag/")
	if !ok {
		return Version{}, unknown
	}
	v, ok := Parse(tag)
	if !ok {
		return Version{}, unknown
	}
	return v, nil
}
