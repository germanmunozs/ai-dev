package gitmanager

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// windowsUserDirs is a Windows user with HOME, APPDATA and an unset
// XDG_CONFIG_HOME, each in its own temporary directory.
type windowsUserDirs struct {
	home, appData string // Git's form
}

func newWindowsUserDirs(t *testing.T) windowsUserDirs {
	t.Helper()
	return windowsUserDirs{home: windowsForm(t, t.TempDir()), appData: windowsForm(t, t.TempDir())}
}

func (d windowsUserDirs) user() UserContext {
	return UserContext{Windows: true, Home: []byte(d.home), AppData: []byte(d.appData)}
}

func (d windowsUserDirs) appDataFile(name string) string { return d.appData + "/Git/" + name }
func (d windowsUserDirs) homeFile(name string) string    { return d.home + "/.config/git/" + name }

func toolVersion(t *testing.T, version string) GitToolIdentity {
	t.Helper()
	tool, err := NewGitToolIdentity(GitToolIdentityInput{
		InvocationMode: InvocationModeDirect, InvocationPath: "C:/Git/mingw64/bin/git.exe", InvocationPathDigest: testSHA256,
		InvocationDevice: "1", InvocationInode: "2", EffectiveExecutablePath: "C:/Git/mingw64/bin/git.exe", EffectiveExecutableDigest: testSHA256,
		Version: version, ExecPath: "C:/Git/mingw64/libexec/git-core", Capabilities: []string{"init"}, EnvironmentSelectors: map[string]string{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return tool
}

func sourcePaths(sources []InspectedSourceIdentity) []string {
	var paths []string
	for _, source := range sources {
		paths = append(paths, string(source.Path.Bytes()))
	}
	return paths
}

func hasIncompatibility(incompatibilities []Incompatibility, reason Reason) bool {
	for _, incompatibility := range incompatibilities {
		if incompatibility.Reason == reason {
			return true
		}
	}
	return false
}

// G-02 order: system, the chosen XDG file, global, local. Each source is
// listed in that order; reading them comes with source_windows.go (T111),
// so here they are unsupported and the evaluation is an error.
func TestEvaluateConfigWindowsOrder(t *testing.T) {
	dirs := newWindowsUserDirs(t)
	in := ConfigInputs{
		Windows: true, Home: []byte(dirs.home), AppData: []byte(dirs.appData), GitVersion: "2.56.1",
		ToolchainSources: [][]byte{[]byte("C:/Git/etc/gitconfig")}, CommonDir: []byte(dirs.home + "/repo/.git"),
	}
	want := []string{"C:/Git/etc/gitconfig", dirs.homeFile("config"), dirs.home + "/.gitconfig", dirs.home + "/repo/.git/config"}
	if got := sourcePaths(EvaluateConfig(in).Sources); !slices.Equal(got, want) {
		t.Fatalf("sources %q, want %q", got, want)
	}
	in.XDGConfigHome = []byte(dirs.home + "/xdg")
	want[1] = dirs.home + "/xdg/git/config"
	if got := sourcePaths(EvaluateConfig(in).Sources); !slices.Equal(got, want) {
		t.Fatalf("with XDG_CONFIG_HOME: sources %q, want %q", got, want)
	}
}

// G-02.1: HOME must be absolute on a drive; a relative, UNC, rooted or
// empty HOME refuses.
func TestEvaluateConfigWindowsRefusesHome(t *testing.T) {
	for _, home := range []string{"", "Users/u", `\\server\share\u`, "//server/share/u", "/Users/u", "C:Users/u", "c:/Users/u"} {
		evaluation := EvaluateConfig(ConfigInputs{Windows: true, Home: []byte(home), GitVersion: "2.56.1"})
		if evaluation.State != ObservationError || !hasIncompatibility(evaluation.Incompatibilities, ReasonAttributesIncompatible) {
			t.Errorf("HOME %q: state %s, %v", home, evaluation.State, evaluation.Incompatibilities)
		}
	}
}

// G-02.1: HOME, else HOMEDRIVE+HOMEPATH when that is a directory, else
// USERPROFILE; each in Git's form.
func TestWindowsUserContextHome(t *testing.T) {
	directory := t.TempDir()
	drive, homePath := directory[:2], directory[2:]
	for _, test := range []struct {
		name string
		env  map[string]string
		want string
	}{
		{"HOME", map[string]string{"HOME": `C:\Users\h`, "HOMEDRIVE": drive, "HOMEPATH": homePath, "USERPROFILE": `C:\Users\p`}, "C:/Users/h"},
		{"HOME lower-case drive", map[string]string{"HOME": `c:\Users\h`}, "C:/Users/h"},
		{"empty HOME stays", map[string]string{"HOME": "", "USERPROFILE": `C:\Users\p`}, ""},
		{"HOMEDRIVE+HOMEPATH", map[string]string{"HOMEDRIVE": drive, "HOMEPATH": homePath, "USERPROFILE": `C:\Users\p`}, windowsForm(t, directory)},
		{"HOMEPATH not a directory", map[string]string{"HOMEDRIVE": drive, "HOMEPATH": homePath + `\missing`, "USERPROFILE": `C:\Users\p`}, "C:/Users/p"},
		{"HOMEDRIVE alone", map[string]string{"HOMEDRIVE": drive, "USERPROFILE": `C:\Users\p`}, "C:/Users/p"},
		{"USERPROFILE", map[string]string{"USERPROFILE": `C:\Users\p`}, "C:/Users/p"},
		{"UNC kept for refusal", map[string]string{"HOME": `\\server\share\u`}, `\\server\share\u`},
	} {
		t.Run(test.name, func(t *testing.T) {
			lookup := func(name string) (string, bool) { value, ok := test.env[name]; return value, ok }
			isDir := func(name string) bool { info, err := os.Stat(name); return err == nil && info.IsDir() }
			user := WindowsUserContext(lookup, isDir)
			if !user.Windows || string(user.Home) != test.want {
				t.Fatalf("HOME %q, want %q", user.Home, test.want)
			}
		})
	}
	user := WindowsUserContext(func(name string) (string, bool) {
		value, ok := map[string]string{"HOME": `C:\h`, "APPDATA": `C:\h\AppData\Roaming`, "XDG_CONFIG_HOME": `D:\xdg`, "GIT_ATTR_NOSYSTEM": "1"}[name]
		return value, ok
	}, func(string) bool { return false })
	if string(user.AppData) != "C:/h/AppData/Roaming" || string(user.XDGConfigHome) != "D:/xdg" || string(user.AttrNoSystem) != "1" {
		t.Fatalf("user %+v", user)
	}
}

// G-02.2: %APPDATA%\Git\<name> alone is read from 2.46 on and ignored on
// 2.45; both it and $HOME\.config\git\<name> cannot be evaluated exactly;
// XDG_CONFIG_HOME wins over both.
func TestWindowsXDGFile(t *testing.T) {
	for _, name := range []string{"config", "attributes", "ignore"} {
		t.Run(name, func(t *testing.T) {
			dirs := newWindowsUserDirs(t)
			choose := func(version string, xdg []byte) (string, bool) {
				file, ok := windowsXDGFile([]byte(dirs.home), xdg, []byte(dirs.appData), version, name)
				return string(file), ok
			}
			for _, version := range []string{"2.45.0", "2.46.0", "2.56.1"} {
				if file, ok := choose(version, nil); !ok || file != dirs.homeFile(name) {
					t.Fatalf("%s, neither file: %q %v", version, file, ok)
				}
			}
			writeTestFile(t, filepath.FromSlash(dirs.appDataFile(name)), nil)
			if file, ok := choose("2.45.0", nil); !ok || file != dirs.homeFile(name) {
				t.Fatalf("2.45.0, APPDATA only: %q %v", file, ok)
			}
			for _, version := range []string{"2.46.0", "2.56.1", "3.0.0"} {
				if file, ok := choose(version, nil); !ok || file != dirs.appDataFile(name) {
					t.Fatalf("%s, APPDATA only: %q %v", version, file, ok)
				}
			}
			writeTestFile(t, filepath.FromSlash(dirs.homeFile(name)), nil)
			for _, version := range []string{"2.45.0", "2.56.1"} {
				if file, ok := choose(version, nil); ok {
					t.Fatalf("%s, both: chose %q", version, file)
				}
			}
			if file, ok := choose("2.56.1", []byte(`D:\xdg`)); !ok || file != "D:/xdg/git/"+name {
				t.Fatalf("XDG_CONFIG_HOME: %q %v", file, ok)
			}
			if file, ok := choose("unknown", nil); ok {
				t.Fatalf("unparsed version: chose %q", file)
			}
			if err := os.Remove(filepath.FromSlash(dirs.appDataFile(name))); err != nil {
				t.Fatal(err)
			}
			if file, ok := choose("2.56.1", nil); !ok || file != dirs.homeFile(name) {
				t.Fatalf("HOME only: %q %v", file, ok)
			}
			if _, ok := windowsXDGFile([]byte(dirs.home), nil, []byte("relative"), "2.56.1", name); ok {
				t.Fatal("a relative APPDATA was accepted")
			}
		})
	}
}

// G-02.2: both XDG configuration files refuse the evaluation with
// attributes_incompatible.
func TestEvaluateConfigWindowsRefusesBothXDGFiles(t *testing.T) {
	dirs := newWindowsUserDirs(t)
	writeTestFile(t, filepath.FromSlash(dirs.appDataFile("config")), nil)
	writeTestFile(t, filepath.FromSlash(dirs.homeFile("config")), nil)
	evaluation := EvaluateConfig(ConfigInputs{Windows: true, Home: []byte(dirs.home), AppData: []byte(dirs.appData), GitVersion: "2.56.1"})
	found := false
	for _, incompatibility := range evaluation.Incompatibilities {
		found = found || incompatibility.Reason == ReasonAttributesIncompatible && strings.Contains(incompatibility.Subject, "XDG")
	}
	if !found || slices.Contains(sourcePaths(evaluation.Sources), dirs.appDataFile("config")) {
		t.Fatalf("incompatibilities %v, sources %q", evaluation.Incompatibilities, sourcePaths(evaluation.Sources))
	}
}

func configWith(entries map[string]string) ConfigEvaluation {
	var evaluation ConfigEvaluation
	for key, value := range entries {
		evaluation.values = append(evaluation.values, configRecord{line: configLine{key: key, value: value, hasValue: true}})
	}
	return evaluation
}

func windowsInspection(t *testing.T, user UserContext, version string) *inspection {
	t.Helper()
	return &inspection{req: InspectRequest{User: user, Tool: toolVersion(t, version)}}
}

// G-02.3: the core.excludesFile and core.attributesFile defaults use the
// chosen directory; configured values resolve "~/" from HOME and accept a
// path on a drive; anything else refuses.
func TestWindowsUserFiles(t *testing.T) {
	dirs := newWindowsUserDirs(t)
	writeTestFile(t, filepath.FromSlash(dirs.appDataFile("ignore")), nil)
	writeTestFile(t, filepath.FromSlash(dirs.appDataFile("attributes")), nil)
	for _, test := range []struct {
		version             string
		config              map[string]string
		excludes, attribute string
		explicit, refused   bool
	}{
		{"2.56.1", nil, dirs.appDataFile("ignore"), dirs.appDataFile("attributes"), false, false},
		{"2.45.0", nil, dirs.homeFile("ignore"), dirs.homeFile("attributes"), false, false},
		{"2.56.1", map[string]string{"core.excludesfile": "~/ignores", "core.attributesfile": `d:\attrs`}, dirs.home + "/ignores", "D:/attrs", true, false},
		{"2.56.1", map[string]string{"core.excludesfile": "/ignores"}, "", dirs.appDataFile("attributes"), false, true},
		{"2.56.1", map[string]string{"core.attributesfile": `\\server\share\attrs`}, dirs.appDataFile("ignore"), "", false, true},
		{"2.56.1", map[string]string{"core.attributesfile": "~user/attrs"}, dirs.appDataFile("ignore"), "", false, true},
	} {
		s := windowsInspection(t, dirs.user(), test.version)
		var ignoreInputs IgnoreInputs
		attributeInputs := AttributeInputs{SystemFiles: [][]byte{[]byte("C:/Git/etc/gitattributes")}}
		s.windowsUserFiles(configWith(test.config), &ignoreInputs, &attributeInputs)
		if string(ignoreInputs.ExcludesFile) != test.excludes || string(attributeInputs.GlobalFile) != test.attribute ||
			attributeInputs.GlobalExplicit != test.explicit || (len(s.incompatibilities) > 0) != test.refused {
			t.Errorf("%s %v: excludes %q attributes %q explicit %v incompatibilities %v", test.version, test.config,
				ignoreInputs.ExcludesFile, attributeInputs.GlobalFile, attributeInputs.GlobalExplicit, s.incompatibilities)
		}
	}
	s := windowsInspection(t, dirs.user(), "2.56.1")
	replay := s.windowsReplayDefaults(func(key string) bool { return key == "core.attributesfile" })
	if len(replay) != 1 || replay[0].Key != "core.excludesfile" || replay[0].Value != dirs.appDataFile("ignore") {
		t.Fatalf("replay %+v", replay)
	}
	writeTestFile(t, filepath.FromSlash(dirs.homeFile("ignore")), nil)
	s = windowsInspection(t, dirs.user(), "2.56.1")
	var ignoreInputs IgnoreInputs
	var attributeInputs AttributeInputs
	s.windowsUserFiles(configWith(nil), &ignoreInputs, &attributeInputs)
	if len(s.incompatibilities) != 1 || s.incompatibilities[0].Reason != ReasonAttributesIncompatible {
		t.Fatalf("both ignore files: %v", s.incompatibilities)
	}
}

// G-02: GIT_ATTR_NOSYSTEM drops the system attributes and nothing else;
// GIT_CONFIG_NOSYSTEM, a GIT_CONFIG* override refused as on every
// platform, leaves them.
func TestWindowsAttrNoSystem(t *testing.T) {
	dirs := newWindowsUserDirs(t)
	system := [][]byte{[]byte("C:/Git/etc/gitattributes")}
	for _, test := range []struct {
		value           []byte
		overrides, kept bool
		refused         bool
	}{
		{nil, false, true, false}, {[]byte("1"), false, false, false}, {[]byte("true"), false, false, false},
		{[]byte("0"), false, true, false}, {[]byte(""), false, true, false}, {[]byte("maybe"), false, true, true},
		{nil, true, true, false},
	} {
		user := dirs.user()
		user.AttrNoSystem, user.EnvironmentOverrides = test.value, test.overrides
		s := windowsInspection(t, user, "2.56.1")
		var ignoreInputs IgnoreInputs
		attributeInputs := AttributeInputs{SystemFiles: system}
		s.windowsUserFiles(configWith(nil), &ignoreInputs, &attributeInputs)
		if (attributeInputs.SystemFiles != nil) != test.kept || (len(s.incompatibilities) > 0) != test.refused {
			t.Errorf("GIT_ATTR_NOSYSTEM %q overrides %v: system %q incompatibilities %v", test.value, test.overrides, attributeInputs.SystemFiles, s.incompatibilities)
		}
	}
	evaluation := EvaluateConfig(ConfigInputs{Windows: true, Home: []byte(dirs.home), GitVersion: "2.56.1", EnvironmentOverrides: true,
		ToolchainSources: [][]byte{[]byte("C:/Git/etc/gitconfig")}})
	if !hasIncompatibility(evaluation.Incompatibilities, ReasonAttributesIncompatible) {
		t.Fatal("GIT_CONFIG_NOSYSTEM was not refused")
	}
}

// G-02.4: includeIf "gitdir:" refuses on Windows; gitdir/i: and onbranch:
// are evaluated, with paths in Git's form.
func TestWindowsIncludeConditions(t *testing.T) {
	e := &configEvaluator{in: ConfigInputs{Windows: true, Home: []byte("C:/Users/u"), GitDir: []byte("C:/Users/u/Work/Repo/.git"), Branch: []byte("feature/x")}}
	from := []byte("C:/Users/u/.gitconfig")
	for _, test := range []struct {
		condition          string
		matched, supported bool
	}{
		{"gitdir:C:/Users/u/Work/", false, false},
		{"gitdir:~/work/", false, false},
		{"gitdir/i:c:/users/u/work/", true, true},
		{"gitdir/i:C:/Users/u/Other/", false, true},
		{"gitdir/i:~/WORK/", true, true},
		{"gitdir/i:repo/.git", true, true},
		{"gitdir/i:./work/", true, true},
		{`gitdir/i:C:\Users\u\Work\`, false, false},
		{"onbranch:feature/", true, true},
		{"onbranch:main", false, true},
	} {
		matched, supported := e.includeCondition(test.condition, from)
		if matched != test.matched || supported != test.supported {
			t.Errorf("%s: matched %v supported %v", test.condition, matched, supported)
		}
	}
	for value, want := range map[string]string{
		"~/inc": "C:/Users/u/inc", "c:/inc": "C:/inc", `D:\inc\x`: "D:/inc/x", "sub/inc": "C:/Users/u/sub/inc", `sub\inc`: "C:/Users/u/sub/inc",
		"/inc": "", "C:inc": "", `\\server\share\inc`: "", "~user/inc": "",
	} {
		target, ok := e.expandIncludePath(value, from)
		if ok != (want != "") || ok && string(target) != want {
			t.Errorf("include %q: %q %v", value, target, ok)
		}
	}
}

// G-02 against real Git: in a controlled environment, the file Git reads
// for each row is the one windowsXDGFile and WindowsUserContext choose, and
// GIT_ATTR_NOSYSTEM and GIT_CONFIG_NOSYSTEM act on attributes as modeled.
// The runner's Git and, in CI, PortableGit 2.45.0 (T090).
func TestWindowsConfigSourcesRealGit(t *testing.T) {
	for _, host := range hostGits(t) {
		execPath := gitExecPath(t, host)
		// The exec path's copy of the real Git: a launcher would set HOME.
		git := filepath.Join(filepath.FromSlash(execPath), "git.exe")
		version := strings.Fields(runGit(git, t.TempDir(), nil, "", "version").output)[2]
		t.Run(version, func(t *testing.T) {
			origin := func(dirs windowsUserDirs, env []string, key string) string {
				observation := runGit(git, dirs.home, env, "", "config", "--show-origin", "--get", key)
				if observation.err != nil {
					return ""
				}
				first, _, _ := strings.Cut(observation.output, "\t")
				return strings.ReplaceAll(strings.TrimPrefix(first, "file:"), `\`, "/")
			}
			sentinel := []byte("[sentinel]\n\trow = 1\n")
			for _, row := range []struct {
				name             string
				appData, homeXDG bool
			}{{"APPDATA only", true, false}, {"HOME only", false, true}, {"both", true, true}} {
				t.Run(row.name, func(t *testing.T) {
					dirs := newWindowsUserDirs(t)
					if row.appData {
						writeTestFile(t, filepath.FromSlash(dirs.appDataFile("config")), sentinel)
					}
					if row.homeXDG {
						writeTestFile(t, filepath.FromSlash(dirs.homeFile("config")), sentinel)
					}
					read := origin(dirs, []string{"HOME=" + dirs.home, "APPDATA=" + dirs.appData}, "sentinel.row")
					chosen, ok := windowsXDGFile([]byte(dirs.home), nil, []byte(dirs.appData), version, "config")
					switch {
					case !ok:
						t.Logf("Git %s read %q; the evaluation refuses", version, read)
						if !row.appData || !row.homeXDG {
							t.Fatal("refused a single file")
						}
					case sourceExists(string(chosen)):
						if !strings.EqualFold(read, string(chosen)) {
							t.Fatalf("Git read %q, the evaluation chose %q", read, chosen)
						}
					default:
						if read != "" {
							t.Fatalf("Git read %q, the evaluation reads nothing", read)
						}
					}
				})
			}
			// The same choice for attributes and ignore, read back with
			// check-attr and check-ignore, also when another file of the
			// same directory exists only in the other one (T117 review R7).
			for _, row := range []struct {
				name             string
				appData, homeXDG []string
			}{
				{"attributes and ignore in APPDATA", []string{"attributes", "ignore"}, nil},
				{"attributes and ignore in HOME", nil, []string{"attributes", "ignore"}},
				{"attributes and ignore in both", []string{"attributes", "ignore"}, []string{"attributes", "ignore"}},
				{"config in APPDATA, ignore in HOME", []string{"config"}, []string{"ignore"}},
				{"config in APPDATA, attributes in HOME", []string{"config"}, []string{"attributes"}},
			} {
				t.Run(row.name, func(t *testing.T) {
					dirs := newWindowsUserDirs(t)
					contents := map[string]string{
						"config": "[sentinel]\n\trow = 1\n", "attributes": "probe.txt sentinel=%s\n", "ignore": "probe-%s.txt\n",
					}
					write := func(file, name, place string) {
						content := contents[name]
						if strings.Contains(content, "%s") {
							content = fmt.Sprintf(content, place)
						}
						writeTestFile(t, filepath.FromSlash(file), []byte(content))
					}
					for _, name := range row.appData {
						write(dirs.appDataFile(name), name, "appdata")
					}
					for _, name := range row.homeXDG {
						write(dirs.homeFile(name), name, "home")
					}
					repository := dirs.home + "/repo"
					env := []string{"HOME=" + dirs.home, "APPDATA=" + dirs.appData}
					if observation := runGit(git, dirs.home, env, "", "init", "-q", repository); observation.err != nil {
						t.Fatalf("init: %v: %s", observation.err, observation.output)
					}
					attr := runGit(git, repository, env, "", "check-attr", "sentinel", "--", "probe.txt").output
					gitAttribute := strings.TrimSpace(attr[strings.LastIndex(attr, ":")+1:])
					gitIgnores := map[string]bool{}
					for _, place := range []string{"appdata", "home"} {
						gitIgnores[place] = runGit(git, repository, env, "", "check-ignore", "-q", "probe-"+place+".txt").err == nil
					}
					for _, name := range []string{"attributes", "ignore"} {
						chosen, ok := windowsXDGFile([]byte(dirs.home), nil, []byte(dirs.appData), version, name)
						if !ok {
							if !slices.Contains(row.appData, name) || !slices.Contains(row.homeXDG, name) {
								t.Fatalf("%s: refused without both files", name)
							}
							t.Logf("Git %s, both %s files: attribute %q, ignores %v; the evaluation refuses", version, name, gitAttribute, gitIgnores)
							continue
						}
						place := ""
						if sourceExists(string(chosen)) {
							place = map[bool]string{true: "appdata", false: "home"}[string(chosen) == dirs.appDataFile(name)]
						}
						switch name {
						case "attributes":
							want := place
							if want == "" {
								want = "unspecified"
							}
							if gitAttribute != want {
								t.Errorf("attributes: Git %q, the evaluation chose %q (%s)", gitAttribute, want, chosen)
							}
						case "ignore":
							for _, candidate := range []string{"appdata", "home"} {
								if gitIgnores[candidate] != (place == candidate) {
									t.Errorf("ignore: Git ignores probe-%s.txt %v, the evaluation chose %q", candidate, gitIgnores[candidate], chosen)
								}
							}
						}
					}
				})
			}
			t.Run("XDG_CONFIG_HOME", func(t *testing.T) {
				dirs := newWindowsUserDirs(t)
				xdg := windowsForm(t, t.TempDir())
				writeTestFile(t, filepath.FromSlash(xdg+"/git/config"), sentinel)
				writeTestFile(t, filepath.FromSlash(dirs.appDataFile("config")), []byte("[sentinel]\n\trow = 2\n"))
				read := origin(dirs, []string{"HOME=" + dirs.home, "APPDATA=" + dirs.appData, "XDG_CONFIG_HOME=" + xdg}, "sentinel.row")
				if chosen, ok := windowsXDGFile([]byte(dirs.home), []byte(xdg), []byte(dirs.appData), version, "config"); !ok || !strings.EqualFold(read, string(chosen)) {
					t.Fatalf("Git read %q, the evaluation chose %q", read, chosen)
				}
			})
			t.Run("HOME resolution", func(t *testing.T) {
				dirs := newWindowsUserDirs(t)
				profile := windowsForm(t, t.TempDir())
				native := filepath.FromSlash(dirs.home)
				writeTestFile(t, filepath.Join(native, ".gitconfig"), sentinel)
				writeTestFile(t, filepath.FromSlash(profile+"/.gitconfig"), []byte("[sentinel]\n\trow = 2\n"))
				for _, env := range [][]string{
					{"HOME=" + dirs.home},
					{"HOMEDRIVE=" + native[:2], "HOMEPATH=" + native[2:], "USERPROFILE=" + profile},
					{"HOMEDRIVE=" + native[:2], "HOMEPATH=" + native[2:] + `\missing`, "USERPROFILE=" + profile},
					{"USERPROFILE=" + profile},
				} {
					lookup := func(name string) (string, bool) {
						for _, entry := range env {
							if key, value, _ := strings.Cut(entry, "="); key == name {
								return value, true
							}
						}
						return "", false
					}
					user := WindowsUserContext(lookup, func(name string) bool { info, err := os.Stat(name); return err == nil && info.IsDir() })
					read := origin(dirs, env, "sentinel.row")
					if !strings.EqualFold(read, string(user.Home)+"/.gitconfig") {
						t.Errorf("%q: Git read %q, HOME is %q", env, read, user.Home)
					}
				}
			})
			t.Run("system attributes", func(t *testing.T) {
				dirs := newWindowsUserDirs(t)
				repository := filepath.Join(filepath.FromSlash(dirs.home), "repo")
				base := []string{"HOME=" + dirs.home}
				if observation := runGit(git, dirs.home, base, "", "init", "-q", repository); observation.err != nil {
					t.Fatalf("init: %v: %s", observation.err, observation.output)
				}
				systemFile := path.Dir(path.Dir(path.Dir(execPath))) + "/etc/gitattributes"
				for _, extra := range [][]string{nil, {"GIT_ATTR_NOSYSTEM=1"}, {"GIT_CONFIG_NOSYSTEM=1"}} {
					observation := runGit(git, repository, append(slices.Clone(base), extra...), "", "check-attr", "diff", "--", "x.doc")
					gitReadsSystem := strings.Contains(observation.output, "astextplain")
					user := dirs.user()
					for _, entry := range extra {
						if value, ok := strings.CutPrefix(entry, "GIT_ATTR_NOSYSTEM="); ok {
							user.AttrNoSystem = []byte(value)
						}
					}
					s := windowsInspection(t, user, version)
					var ignoreInputs IgnoreInputs
					attributeInputs := AttributeInputs{SystemFiles: [][]byte{[]byte(systemFile)}}
					s.windowsUserFiles(configWith(nil), &ignoreInputs, &attributeInputs)
					if gitReadsSystem != (attributeInputs.SystemFiles != nil) {
						t.Errorf("%q: Git reads the system attributes %v (%s), the evaluation %v", extra, gitReadsSystem, observation.output, attributeInputs.SystemFiles != nil)
					}
				}
			})
		})
	}
}
