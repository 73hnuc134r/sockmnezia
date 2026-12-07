package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPrefsCloseToTrayDefault(t *testing.T) {
	dir := t.TempDir()
	if p := loadPrefs(dir).Get(); !p.CloseToTray || p.Version != prefsVersion {
		t.Fatalf("new prefs: %+v", p)
	}

	// A file from before versioning, with the old Linux default (off): on once outside Windows.
	os.WriteFile(filepath.Join(dir, "desktop.json"), []byte(`{"close_to_tray": false, "check_updates": true}`), 0o600)
	s := loadPrefs(dir)
	if got, want := s.Get().CloseToTray, runtime.GOOS != "windows"; got != want {
		t.Fatalf("old prefs: close_to_tray %v, want %v", got, want)
	}

	// Turned off after that: it stays off.
	s.Update(func(p *Prefs) { p.CloseToTray = false })
	if loadPrefs(dir).Get().CloseToTray {
		t.Fatal("a choice made in Settings was overridden")
	}
}
