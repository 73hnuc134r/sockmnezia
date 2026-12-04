package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func updateMethod() string {
	exe, err := selfPath()
	if err != nil {
		return ""
	}
	dir := filepath.Dir(exe)
	if _, err := os.Stat(filepath.Join(dir, "uninstall.exe")); err == nil {
		return UpdateInstaller
	}
	if writable(dir) {
		return UpdatePortable
	}
	return ""
}

// startLater runs a command line through cmd after a short pause, hidden and detached, so it outlives this
// process (which quits right after, also releasing the single-instance lock).
func startLater(line string) error {
	cmd := exec.Command("cmd")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CmdLine:       `cmd /d /c "ping -n 3 127.0.0.1 >nul & ` + line + `"`,
		HideWindow:    true,
		CreationFlags: 0x08000000 | 0x00000008, // CREATE_NO_WINDOW | DETACHED_PROCESS
	}
	return cmd.Start()
}

func applyUpdate(method, path string) error {
	exe, err := selfPath()
	if err != nil {
		return err
	}
	switch method {
	case UpdateInstaller:
		// The installer closes a running copy itself; /S runs it without pages. Then start the new version.
		return startLater(fmt.Sprintf(`"%s" /S & start "" "%s"`, path, exe))
	case UpdatePortable:
		dir := filepath.Dir(exe)
		if err := unzipTo(path, dir, map[string]bool{"sockmnezia.exe": true, "wintun.dll": true}); err != nil {
			return err
		}
		// A running program can be renamed on Windows (not overwritten): move it aside, put the new one in place.
		for _, n := range []string{"sockmnezia.exe", "wintun.dll"} {
			p := filepath.Join(dir, n)
			if _, err := os.Stat(p + ".new"); err != nil {
				continue
			}
			os.Remove(p + ".old")
			if _, err := os.Stat(p); err == nil {
				if err := os.Rename(p, p+".old"); err != nil {
					return err
				}
			}
			if err := os.Rename(p+".new", p); err != nil {
				os.Rename(p+".old", p)
				return err
			}
		}
		return startLater(fmt.Sprintf(`start "" "%s"`, filepath.Join(dir, "sockmnezia.exe")))
	}
	return errNoUpdate
}

// unzipTo extracts the listed files of a zip into dir as <name>.new.
func unzipTo(path, dir string, want map[string]bool) error {
	r, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer r.Close()
	found := false
	for _, f := range r.File {
		name := filepath.Base(f.Name)
		if !want[strings.ToLower(name)] || f.FileInfo().IsDir() {
			continue
		}
		in, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(filepath.Join(dir, name+".new"))
		if err != nil {
			in.Close()
			return err
		}
		_, err = io.Copy(out, io.LimitReader(in, 400<<20))
		in.Close()
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		if strings.EqualFold(name, "sockmnezia.exe") {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("the archive has no sockmnezia.exe")
	}
	return nil
}
