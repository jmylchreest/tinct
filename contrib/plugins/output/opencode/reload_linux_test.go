package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestListeningTerminal(t *testing.T) {
	mask := fmt.Sprintf("%016x", 1<<(unix.SIGUSR2-1))
	for _, tc := range []struct {
		name, exe, tty, mask string
		uid                  int
		want                 bool
	}{
		{"interactive", "opencode", "/dev/pts/12", mask, 1000, true},
		{"service", "opencode", "/dev/null", mask, 1000, false},
		{"desktop", "opencode-desktop", "/dev/pts/12", mask, 1000, false},
		{"other user", "opencode", "/dev/pts/12", mask, 1001, false},
		{"unhandled", "opencode", "/dev/pts/12", "0000000000000000", 1000, false},
		{"unknown", "opencode", "/dev/pts/12", "bad-mask", 1000, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "fd"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("/usr/bin/"+tc.exe, filepath.Join(dir, "exe")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(tc.tty, filepath.Join(dir, "fd", "0")); err != nil {
				t.Fatal(err)
			}
			status := fmt.Sprintf("Uid:\t%d %d %d %d\nSigCgt:\t%s\n", tc.uid, tc.uid, tc.uid, tc.uid, tc.mask)
			if err := os.WriteFile(filepath.Join(dir, "status"), []byte(status), 0o600); err != nil {
				t.Fatal(err)
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if got := listeningTerminal(root, ".", 1000); got != tc.want {
				t.Errorf("listeningTerminal = %v, want %v", got, tc.want)
			}
		})
	}
}
