package gitmanager

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// windowsForm is path in Git for Windows' form: forward slashes and an
// upper-case drive letter.
func windowsForm(t *testing.T, path string) string {
	t.Helper()
	form := []byte(filepath.ToSlash(path))
	if len(form) >= 3 && form[0] >= 'a' && form[0] <= 'z' {
		form[0] -= 'a' - 'A'
	}
	if !isDrivePath(form) {
		t.Fatalf("%s is not on a drive", path)
	}
	return string(form)
}

func windowsTool(t *testing.T, execPath string, digest ContentDigest) GitToolIdentity {
	t.Helper()
	tool, err := NewGitToolIdentity(GitToolIdentityInput{
		InvocationMode: InvocationModeDirect, InvocationPath: "C:/Git/cmd/git.exe", InvocationPathDigest: testSHA256,
		InvocationDevice: "1", InvocationInode: "2", EffectiveExecutablePath: "C:/Git/mingw64/bin/git.exe", EffectiveExecutableDigest: digest,
		Version: "2.45.0", ExecPath: execPath, Capabilities: []string{"init"}, EnvironmentSelectors: map[string]string{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return tool
}

func writeTestFile(t *testing.T, name string, contents []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, contents, 0o644); err != nil {
		t.Fatal(err)
	}
}

// fakeWindowsInstallation is a Git for Windows root with the real Git and
// its exec path's copy, both with the given bytes, and %ProgramData% in a
// temporary directory.
func fakeWindowsInstallation(t *testing.T, msys string, contents []byte) (root, programData string) {
	t.Helper()
	root, programData = t.TempDir(), t.TempDir()
	writeTestFile(t, filepath.Join(root, msys, "bin", "git.exe"), contents)
	writeTestFile(t, filepath.Join(root, msys, "libexec", "git-core", "git.exe"), contents)
	previous := programDataDir
	programDataDir = func() (string, error) { return programData, nil }
	t.Cleanup(func() { programDataDir = previous })
	return root, programData
}

func layoutStrings(files [][]byte) []string {
	var out []string
	for _, file := range files {
		out = append(out, string(file))
	}
	return out
}

// G-01.1: the verified layout of each MSYS2 environment, with the files the
// installation reads and the ones it must not have.
func TestResolveToolchainLayoutWindows(t *testing.T) {
	contents := []byte("real git")
	for _, msys := range []string{"mingw64", "ucrt64", "clangarm64"} {
		t.Run(msys, func(t *testing.T) {
			root, programData := fakeWindowsInstallation(t, msys, contents)
			form := windowsForm(t, root)
			layout, known := resolveToolchainLayout(windowsTool(t, form+"/"+msys+"/libexec/git-core", contentDigest(contents)))
			if !known {
				t.Fatal("the verified layout is unknown")
			}
			if got, want := layoutStrings(layout.ConfigFiles), []string{form + "/etc/gitconfig"}; !slices.Equal(got, want) {
				t.Fatalf("ConfigFiles %q, want %q", got, want)
			}
			if got, want := layoutStrings(layout.AttributeFiles), []string{form + "/etc/gitattributes"}; !slices.Equal(got, want) {
				t.Fatalf("AttributeFiles %q, want %q", got, want)
			}
			want := []string{form + "/" + msys + "/etc/gitconfig", form + "/" + msys + "/etc/gitattributes", windowsForm(t, programData) + "/Git/config"}
			if got := layoutStrings(layout.MustBeAbsent); !slices.Equal(got, want) {
				t.Fatalf("MustBeAbsent %q, want %q", got, want)
			}
			if present := layout.presentUnverifiedFiles(); len(present) != 0 {
				t.Fatalf("a fresh installation has %q", present)
			}
			for _, file := range want {
				t.Run(filepath.Base(filepath.Dir(file))+"/"+filepath.Base(file), func(t *testing.T) {
					writeTestFile(t, filepath.FromSlash(file), []byte("[core]\n"))
					defer os.Remove(filepath.FromSlash(file))
					if present := layoutStrings(layout.presentUnverifiedFiles()); !slices.Equal(present, []string{file}) {
						t.Fatalf("planted %s, present %q", file, present)
					}
				})
			}
		})
	}
}

// G-01.1: the exec path's Git must have the real Git's bytes, and both the
// frozen effective executable's.
func TestResolveToolchainLayoutWindowsRequiresTheSameGit(t *testing.T) {
	contents := []byte("real git")
	for name, mutate := range map[string]func(t *testing.T, root string) ContentDigest{
		"real Git differs": func(t *testing.T, root string) ContentDigest {
			writeTestFile(t, filepath.Join(root, "mingw64", "bin", "git.exe"), []byte("launcher"))
			return contentDigest(contents)
		},
		"exec path's Git differs": func(t *testing.T, root string) ContentDigest {
			writeTestFile(t, filepath.Join(root, "mingw64", "libexec", "git-core", "git.exe"), []byte("launcher"))
			return contentDigest(contents)
		},
		"real Git missing": func(t *testing.T, root string) ContentDigest {
			if err := os.Remove(filepath.Join(root, "mingw64", "bin", "git.exe")); err != nil {
				t.Fatal(err)
			}
			return contentDigest(contents)
		},
		"real Git is a directory": func(t *testing.T, root string) ContentDigest {
			path := filepath.Join(root, "mingw64", "bin", "git.exe")
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(path, 0o755); err != nil {
				t.Fatal(err)
			}
			return contentDigest(contents)
		},
		"identity froze other bytes": func(t *testing.T, root string) ContentDigest {
			return contentDigest([]byte("other git"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			root, _ := fakeWindowsInstallation(t, "mingw64", contents)
			digest := mutate(t, root)
			if _, known := resolveToolchainLayout(windowsTool(t, windowsForm(t, root)+"/mingw64/libexec/git-core", digest)); known {
				t.Fatal("accepted")
			}
		})
	}
}

// G-01.1: any other exec path or MSYS2 environment is not a verified
// layout, and inspection refuses it as it refuses an unknown one today.
func TestResolveToolchainLayoutWindowsRefusesOtherLayouts(t *testing.T) {
	contents := []byte("real git")
	root, _ := fakeWindowsInstallation(t, "mingw64", contents)
	for _, msys := range []string{"mingw32", "clang64", "usr", "MINGW64"} {
		writeTestFile(t, filepath.Join(root, msys, "bin", "git.exe"), contents)
		writeTestFile(t, filepath.Join(root, msys, "libexec", "git-core", "git.exe"), contents)
	}
	form := windowsForm(t, root)
	for _, execPath := range []string{
		form + "/mingw32/libexec/git-core",
		form + "/clang64/libexec/git-core",
		form + "/usr/libexec/git-core",
		form + "/MINGW64/libexec/git-core",
		form + "/mingw64/lib/git-core",
		form + "/mingw64/libexec/git-core/",
		strings.ToLower(form[:1]) + form[1:] + "/mingw64/libexec/git-core",
		strings.ReplaceAll(form, "/", `\`) + `\mingw64\libexec\git-core`,
		"C:/libexec/git-core",
		"//server/share/mingw64/libexec/git-core",
	} {
		if _, known := resolveToolchainLayout(windowsTool(t, execPath, contentDigest(contents))); known {
			t.Errorf("%s: accepted", execPath)
		}
	}
}

// The default %ProgramData% is the machine's known folder.
func TestProgramDataDir(t *testing.T) {
	dir, err := programDataDir()
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("%s: %v", dir, err)
	}
}

// T117 review R4: in Git for Windows' layout a file of unverified use that
// cannot be proven absent, here behind a directory that denies everyone,
// counts as present.
func TestUnprovenAbsenceCountsAsPresentWindows(t *testing.T) {
	contents := []byte("real git")
	root, programData := fakeWindowsInstallation(t, "mingw64", contents)
	layout, known := resolveToolchainLayout(windowsTool(t, windowsForm(t, root)+"/mingw64/libexec/git-core", contentDigest(contents)))
	if !known {
		t.Fatal("the verified layout is unknown")
	}
	denied := filepath.Join(programData, "Git")
	if err := os.Mkdir(denied, 0o755); err != nil {
		t.Fatal(err)
	}
	setDACL := func(sddl string) {
		t.Helper()
		sd, err := windows.SecurityDescriptorFromString(sddl)
		if err != nil {
			t.Fatal(err)
		}
		dacl, _, err := sd.DACL()
		if err != nil {
			t.Fatal(err)
		}
		if err := windows.SetNamedSecurityInfo(denied, windows.SE_FILE_OBJECT,
			windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
			t.Fatal(err)
		}
	}
	setDACL("D:P(D;;FA;;;WD)")
	t.Cleanup(func() { setDACL("D:P(A;OICI;FA;;;WD)") })
	if _, err := os.Lstat(filepath.Join(denied, "config")); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the denied directory does not deny: %v", err)
	}
	if present := layoutStrings(layout.presentUnverifiedFiles()); !slices.Equal(present, []string{windowsForm(t, programData) + "/Git/config"}) {
		t.Fatalf("present %q", present)
	}
}

// T117 review R8: git init writes core.ignorecase=true on NTFS, so a
// repository that does not exist yet is case-insensitive on Windows.
func TestNewRepositoryPathBehaviourWindows(t *testing.T) {
	ignoreCase, precompose := pathBehaviour(RepositoryObservation{RepositoryKind: RepositoryKindAbsent})
	if !ignoreCase || precompose {
		t.Fatalf("ignore case %v precompose %v", ignoreCase, precompose)
	}
}
