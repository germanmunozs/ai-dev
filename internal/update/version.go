// Package update is ai-dev's only network client: it finds, verifies and
// installs releases (Feature 019). Every request goes through a Source,
// which the build fixes and only tests replace (research R-03).
package update

import (
	"fmt"
	"regexp"
	"strconv"
)

// Version is a release version vMAJOR.MINOR.PATCH (F019-FR-010).
type Version struct{ Major, Minor, Patch int }

// releasePattern is release.yml's tag rule, with each number bounded so
// that it fits an int.
var releasePattern = regexp.MustCompile(`^v([0-9]{1,9})\.([0-9]{1,9})\.([0-9]{1,9})$`)

// Parse accepts exactly vX.Y.Z. Development builds, pseudo-versions and
// "unknown" are not releases and are not comparable.
func Parse(s string) (Version, bool) {
	m := releasePattern.FindStringSubmatch(s)
	if m == nil {
		return Version{}, false
	}
	n := [3]int{}
	for i := range n {
		n[i], _ = strconv.Atoi(m[i+1])
	}
	return Version{n[0], n[1], n[2]}, true
}

// IsRelease reports whether s is a release version.
func IsRelease(s string) bool {
	_, ok := Parse(s)
	return ok
}

// Compare returns -1, 0 or 1 as v is older than, equal to or newer than w.
func (v Version) Compare(w Version) int {
	for _, d := range [3]int{v.Major - w.Major, v.Minor - w.Minor, v.Patch - w.Patch} {
		switch {
		case d < 0:
			return -1
		case d > 0:
			return 1
		}
	}
	return 0
}

func (v Version) String() string {
	return fmt.Sprintf("v%d.%d.%d", v.Major, v.Minor, v.Patch)
}
