package main

import (
	"archive/tar"
	"compress/gzip"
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
	if strings.HasPrefix(exe, "/usr/") || strings.HasPrefix(exe, "/opt/") {
		// Installed by a package: update through the package manager the file belongs to.
		if _, err := exec.LookPath("pkexec"); err != nil {
			return ""
		}
		if _, err := exec.LookPath("dpkg"); err == nil && exec.Command("dpkg", "-S", exe).Run() == nil {
			return UpdateDeb
		}
		if _, err := exec.LookPath("rpm"); err == nil && exec.Command("rpm", "-qf", exe).Run() == nil {
			return UpdateRPM
		}
		return ""
	}
	if writable(filepath.Dir(exe)) {
		return UpdateTarball
	}
	return ""
}

// startLater starts the program again after a short pause, detached, so it outlives this process (which quits
// right after, also releasing the single-instance lock).
func startLater(exe string) error {
	cmd := exec.Command("/bin/sh", "-c", `sleep 2; exec "$0"`, exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	return cmd.Start()
}

func applyUpdate(method, path string) error {
	exe, err := selfPath()
	if err != nil {
		return err
	}
	switch method {
	case UpdateTarball:
		// The new file replaces the old one by rename; the running program keeps its (now unlinked) file.
		tmp := exe + ".new"
		if err := untarBinary(path, tmp); err != nil {
			os.Remove(tmp)
			return err
		}
		if err := os.Rename(tmp, exe); err != nil {
			os.Remove(tmp)
			return err
		}
		return startLater(exe)
	case UpdateDeb, UpdateRPM:
		args := []string{"dpkg", "-i", path}
		if method == UpdateRPM {
			args = []string{"rpm", "-U", "--replacepkgs", path}
		}
		out, err := exec.Command("pkexec", args...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("installing the package failed (or was cancelled): %v %s", err, strings.TrimSpace(string(out)))
		}
		return startLater(exe)
	}
	return errNoUpdate
}

// untarBinary writes the archive's sockmnezia program to dst (executable).
func untarBinary(path, dst string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return fmt.Errorf("the archive has no sockmnezia program")
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || filepath.Base(h.Name) != "sockmnezia" {
			continue
		}
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, io.LimitReader(tr, 400<<20))
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		return err
	}
}
