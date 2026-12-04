package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nuc134r/sockmnezia/core/engine"
)

// In-app update (D48): download the newer release's file for how this copy was installed, verify it against
// the release's SHA256SUMS (engine.DownloadAsset), install it, and restart. A failed download or check leaves
// the installed version as it is. The TUN service's own copy is updated by the TUN launcher the next time TUN
// starts (a service of another version is reinstalled, one administrator prompt).

// Update methods, by how this copy was installed.
const (
	UpdateInstaller = "installer" // Windows per-user installer: run the new one silently
	UpdatePortable  = "portable"  // Windows zip: swap the program file
	UpdateTarball   = "tarball"   // Linux .tar.gz: swap the program file
	UpdateDeb       = "deb"       // Linux .deb: install the package (administrator prompt)
	UpdateRPM       = "rpm"       // Linux .rpm: install the package (administrator prompt)
)

// assetSuffix is the end of the release file's name for each method.
var assetSuffix = map[string]string{
	UpdateInstaller: "-windows-x64-setup.exe",
	UpdatePortable:  "-windows-x64.zip",
	UpdateTarball:   "-linux-x64.tar.gz",
	UpdateDeb:       "-linux-x64.deb",
	UpdateRPM:       "-linux-x64.rpm",
}

// UpdateMethod says how this copy updates itself ("" when it can't: the release page is offered instead).
func (s *Desktop) UpdateMethod() string { return updateMethod() }

// UpdateProgress is the running download, nil when none runs.
func (s *Desktop) UpdateProgress() *engine.DownloadProgress { return s.d.e.UpdateProgress() }

// InstallUpdate downloads, verifies and installs the newer release found by the last update check, then
// restarts the app. It returns before the restart; the app quits a moment later.
func (s *Desktop) InstallUpdate(ctx context.Context) error {
	method := updateMethod()
	u := s.d.e.LastUpdate()
	if method == "" || u == nil || !u.Newer {
		return &engine.Error{Code: engine.CodeUpdateInvalid, Detail: "no update to install here"}
	}
	name := ""
	for _, a := range u.Assets {
		if strings.HasPrefix(a.Name, "sockmnezia-desktop-") && strings.HasSuffix(a.Name, assetSuffix[method]) {
			name = a.Name
		}
	}
	if name == "" {
		return &engine.Error{Code: engine.CodeUpdateInvalid, Detail: "the release has no file for this installation"}
	}
	cx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	dir := filepath.Join(os.TempDir(), "sockmnezia-update")
	path, err := s.d.e.DownloadAsset(cx, name, dir)
	if err != nil {
		return engine.Classify(err)
	}
	if s.d.e.Status().Running { // the new version starts the proxy again on launch
		os.WriteFile(filepath.Join(dataDir(), resumeMarker), nil, 0o600)
	}
	if err := applyUpdate(method, path); err != nil {
		os.Remove(filepath.Join(dataDir(), resumeMarker))
		return engine.Classify(err)
	}
	go func() { // let the call return to the window first
		time.Sleep(300 * time.Millisecond)
		s.d.quit()
	}()
	return nil
}

// selfPath is this program's file, links resolved.
func selfPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// writable reports whether dir accepts new files (a portable copy must be able to replace itself).
func writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".sockmnezia-write-test-*")
	if err != nil {
		return false
	}
	f.Close()
	os.Remove(f.Name())
	return true
}

// cleanupOldUpdate removes what a previous update left next to the program (the replaced file).
func cleanupOldUpdate() {
	if exe, err := selfPath(); err == nil {
		matches, _ := filepath.Glob(filepath.Join(filepath.Dir(exe), "*.old"))
		for _, m := range matches {
			os.Remove(m)
		}
	}
}

var errNoUpdate = errors.New("this installation can't update itself")

// resumeMarker in the data dir: the proxy was running when an update was installed, so the new version starts it.
const resumeMarker = "resume-after-update"

// resumeAfterUpdate reports (once) whether the proxy should start because an update interrupted it.
func resumeAfterUpdate(dir string) bool {
	p := filepath.Join(dir, resumeMarker)
	if _, err := os.Stat(p); err != nil {
		return false
	}
	os.Remove(p)
	return true
}
