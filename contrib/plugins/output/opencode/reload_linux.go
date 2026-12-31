package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

const reloadMethod = "signal"

// The TUI and the background service share an executable. SIGUSR2 terminates
// processes by default, so never broadcast by name or guess on a failed probe.
func reloadTerminals(ctx context.Context) error {
	const proc = "/proc"
	root, err := os.OpenRoot(proc)
	if err != nil {
		return err
	}
	defer root.Close()
	entries, err := os.ReadDir(proc)
	if err != nil {
		return err
	}
	var lastErr error
	for _, entry := range entries {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 1 {
			continue
		}
		dir := entry.Name()
		name, err := root.ReadFile(filepath.Join(dir, "comm"))
		if err != nil || !clientName(strings.TrimSpace(string(name))) {
			continue
		}
		if err := notifyTerminal(root, pid, dir); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

func clientName(name string) bool {
	return slices.Contains(clientBinaries, name)
}

func notifyTerminal(root *os.Root, pid int, dir string) error {
	// Pin the process before checking its identity so a recycled PID cannot
	// redirect the signal. Older kernels without pidfds skip live reload.
	fd, err := unix.PidfdOpen(pid, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if listeningTerminal(root, dir, os.Geteuid()) {
		return unix.PidfdSendSignal(fd, unix.SIGUSR2, nil, 0)
	}
	return nil
}

func listeningTerminal(root *os.Root, dir string, uid int) bool {
	exe, err := root.Readlink(filepath.Join(dir, "exe"))
	if err != nil || !clientName(filepath.Base(exe)) {
		return false
	}
	tty, err := root.Readlink(filepath.Join(dir, "fd", "0"))
	if err != nil || !strings.HasPrefix(tty, "/dev/pts/") {
		return false
	}
	data, err := root.ReadFile(filepath.Join(dir, "status"))
	if err != nil {
		return false
	}
	owned, caught := false, false
	for line := range strings.SplitSeq(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "Uid:":
			owned = len(fields) == 5 && fields[1] == strconv.Itoa(uid) && fields[2] == fields[1]
		case "SigCgt:":
			mask, err := strconv.ParseUint(fields[1], 16, 64)
			caught = err == nil && mask&(1<<(unix.SIGUSR2-1)) != 0
		}
	}
	return owned && caught
}
