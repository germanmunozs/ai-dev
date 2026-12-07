package update

import "testing"

// TestParse proves F019-FR-010 and research R-07: only vX.Y.Z is a
// release, with release.yml's tag rule (leading zeros allowed).
func TestParse(t *testing.T) {
	valid := map[string]Version{
		"v0.6.0":         {0, 6, 0},
		"v10.20.30":      {10, 20, 30},
		"v999999999.0.0": {999999999, 0, 0},
		"v01.2.3":        {1, 2, 3},
	}
	for in, want := range valid {
		got, ok := Parse(in)
		if !ok || got != want {
			t.Errorf("Parse(%q) = %v, %v; want %v", in, got, ok, want)
		}
		if !IsRelease(in) {
			t.Errorf("IsRelease(%q) = false", in)
		}
	}
	for _, in := range []string{
		"", "0.6.0", "v0.6", "v0.6.0-dev+abc", "v0.6.0+dirty", "(devel)", "unknown",
		"v1.2.3\x1b[31m", "v1234567890.0.0", " v1.2.3", "v1.2.3 ", "V1.2.3", "v1.2.3.4",
		"v0.6.1-0.20261207000000-abcdef123456",
	} {
		if v, ok := Parse(in); ok {
			t.Errorf("Parse(%q) = %v, want rejection", in, v)
		}
		if IsRelease(in) {
			t.Errorf("IsRelease(%q) = true", in)
		}
	}
}

func TestCompareAndString(t *testing.T) {
	order := []string{"v0.0.1", "v0.1.0", "v0.9.9", "v0.10.0", "v1.0.0", "v1.0.10", "v2.0.0"}
	for i := range order {
		for j := range order {
			a, _ := Parse(order[i])
			b, _ := Parse(order[j])
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := a.Compare(b); got != want {
				t.Errorf("%s.Compare(%s) = %d, want %d", order[i], order[j], got, want)
			}
		}
	}
	if v, _ := Parse("v01.2.3"); v.String() != "v1.2.3" {
		t.Errorf("String() = %q", v.String())
	}
}
