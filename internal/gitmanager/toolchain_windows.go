package gitmanager

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// windowsMsysNames are the MSYS2 environments a Git for Windows
// installation keeps its real Git in (research-git.md G-01).
var windowsMsysNames = map[string]bool{"mingw64": true, "ucrt64": true, "clangarm64": true}

// programDataDir is %ProgramData%, from the known folder rather than the
// environment, which ai-dev controls; tests replace it.
var programDataDir = func() (string, error) {
	return windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
}

// resolveWindowsLayout accepts the verified Git for Windows layout: the
// exec path <root>/<msys>/libexec/git-core, whose git.exe has the bytes of
// <root>/<msys>/bin/git.exe and of the frozen effective executable. The
// installation reads <root>/etc; the MSYS2 environment's own etc and
// %ProgramData%/Git/config were measured unread, so they must be absent
// (research-git.md G-01.1).
func resolveWindowsLayout(tool GitToolIdentity) (toolchainLayout, bool) {
	msysDir, ok := strings.CutSuffix(tool.ExecPath, "/libexec/git-core")
	if !ok || !isDrivePath([]byte(tool.ExecPath)) || !windowsMsysNames[path.Base(msysDir)] {
		return toolchainLayout{}, false
	}
	root := path.Dir(msysDir)
	for _, binary := range []string{msysDir + "/bin/git.exe", tool.ExecPath + "/git.exe"} {
		if digest, err := fileDigest(binary); err != nil || digest != tool.EffectiveExecutableDigest {
			return toolchainLayout{}, false
		}
	}
	programData, err := programDataDir()
	if err != nil {
		return toolchainLayout{}, false
	}
	programDataForm := []byte(filepath.ToSlash(programData))
	if len(programDataForm) >= 3 && programDataForm[0] >= 'a' && programDataForm[0] <= 'z' {
		programDataForm[0] -= 'a' - 'A'
	}
	if !isDrivePath(programDataForm) {
		return toolchainLayout{}, false
	}
	return toolchainLayout{
		ConfigFiles:    [][]byte{[]byte(root + "/etc/gitconfig")},
		AttributeFiles: [][]byte{[]byte(root + "/etc/gitattributes")},
		MustBeAbsent: [][]byte{[]byte(msysDir + "/etc/gitconfig"), []byte(msysDir + "/etc/gitattributes"),
			[]byte(string(programDataForm) + "/Git/config")},
		strictAbsence: true,
	}, true
}

// fileDigest is the SHA-256 of a regular file, in ContentDigest form.
func fileDigest(name string) (ContentDigest, error) {
	file, err := os.Open(filepath.FromSlash(name))
	if err != nil {
		return "", err
	}
	defer file.Close()
	if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", name)
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return ContentDigest(fmt.Sprintf("sha256:%x", hash.Sum(nil))), nil
}
