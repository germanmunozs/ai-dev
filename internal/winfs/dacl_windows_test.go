package winfs

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/sys/windows"
)

// F020-FR-004, research R-06, data-model "Owner-Only Directory".
func TestMkdirOwnerOnly(t *testing.T) {
	user, err := currentUser()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{user.String(), "S-1-5-18", "S-1-5-32-544"}
	slices.Sort(want)

	dir := filepath.Join(t.TempDir(), "state")
	if err := MkdirOwnerOnly(dir); err != nil {
		t.Fatal(err)
	}
	if err := ValidateOwnerOnly(dir); err != nil {
		t.Fatal(err)
	}
	sd := securityOf(t, dir)
	if owner, _, _ := sd.Owner(); !owner.Equals(user) {
		t.Errorf("owner %v, want %v", owner, user)
	}
	if control, _, _ := sd.Control(); control&windows.SE_DACL_PROTECTED == 0 {
		t.Error("DACL not protected")
	}
	if got := allowedSIDs(t, sd); !slices.Equal(sorted(got), want) {
		t.Errorf("directory allows %v, want %v", got, want)
	}

	file := filepath.Join(dir, "update-check.json")
	if err := os.WriteFile(file, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := allowedSIDs(t, securityOf(t, file)); !slices.Equal(sorted(got), want) {
		t.Errorf("file inside allows %v, want %v", got, want)
	}
	if err := MkdirOwnerOnly(dir); err != nil {
		t.Errorf("existing owner-only directory: %v", err)
	}
}

func TestMkdirAllOwnerOnly(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "a", "b", "c")
	if err := MkdirAllOwnerOnly(dir); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{filepath.Join(base, "a"), filepath.Join(base, "a", "b"), dir} {
		if err := ValidateOwnerOnly(d); err != nil {
			t.Errorf("%s: %v", d, err)
		}
	}
	if err := ValidateOwnerOnly(base); err == nil {
		t.Error("the existing parent was changed to owner-only")
	}
}

func TestValidateOwnerOnlyAcceptsAdministratorsAsOwner(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if err := MkdirOwnerOnly(dir); err != nil {
		t.Fatal(err)
	}
	setOwner(t, dir, wellKnown(t, windows.WinBuiltinAdministratorsSid))
	if err := ValidateOwnerOnly(dir); err != nil {
		t.Fatal(err)
	}
}

func TestValidateOwnerOnlyRefuses(t *testing.T) {
	user, err := currentUser()
	if err != nil {
		t.Fatal(err)
	}
	me := user.String()
	cases := []struct {
		name, reason string
		make         func(t *testing.T, dir string)
	}{
		{"inherited DACL", "too_open", func(t *testing.T, dir string) {
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
		}},
		{"Everyone allowed", "too_open", func(t *testing.T, dir string) {
			mkdirSDDL(t, dir, "O:"+me+"D:P(A;OICI;FA;;;"+me+")(A;OICI;FR;;;WD)")
		}},
		{"Users allowed", "too_open", func(t *testing.T, dir string) {
			mkdirSDDL(t, dir, "O:"+me+"D:P(A;OICI;FA;;;"+me+")(A;OICI;FR;;;BU)")
		}},
		{"null DACL", "too_open", func(t *testing.T, dir string) {
			mkdirSDDL(t, dir, "O:"+me+"D:NO_ACCESS_CONTROL")
		}},
		{"foreign owner", "foreign_owner", func(t *testing.T, dir string) {
			if err := MkdirOwnerOnly(dir); err != nil {
				t.Fatal(err)
			}
			setOwner(t, dir, wellKnown(t, windows.WinLocalServiceSid))
		}},
		{"junction", "reparse_point", func(t *testing.T, dir string) {
			target := dir + "-target"
			if err := MkdirOwnerOnly(target); err != nil {
				t.Fatal(err)
			}
			junction(t, dir, target)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "state")
			c.make(t, dir)
			before := securityOf(t, dir).String()
			if err := ValidateOwnerOnly(dir); reasonOf(err) != c.reason {
				t.Errorf("ValidateOwnerOnly = %v, want %s", err, c.reason)
			}
			if err := MkdirOwnerOnly(dir); reasonOf(err) != c.reason {
				t.Errorf("MkdirOwnerOnly = %v, want %s", err, c.reason)
			}
			if after := securityOf(t, dir).String(); after != before {
				t.Errorf("security changed:\n%s\n%s", before, after)
			}
		})
	}
}

func sorted(s []string) []string {
	s = slices.Clone(s)
	slices.Sort(s)
	return s
}
