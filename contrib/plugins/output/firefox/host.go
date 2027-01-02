package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"github.com/fsnotify/fsnotify"
)

var hexColor = regexp.MustCompile("^#[0-9a-fA-F]{6}$")

// Watch the directory so replacing theme.json atomically keeps the subscription.
func serve(path string, in io.Reader, out io.Writer) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()
	if err := watcher.Add(filepath.Dir(path)); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { _, err := io.Copy(io.Discard, in); done <- err }()
	var last []byte
	for {
		// A truncate followed by a write can briefly expose an incomplete file.
		// Keep the last valid theme until the next event.
		if payload := readTheme(path); payload != nil && !bytes.Equal(payload, last) {
			size := len(payload)
			if size > 1<<20 {
				return fmt.Errorf("theme exceeds native message size limit")
			}
			frame := binary.NativeEndian.AppendUint32(nil, uint32(size))
			if _, err := out.Write(append(frame, payload...)); err != nil {
				return err
			}
			last = payload
		}
		select {
		case err := <-done:
			return err
		case err := <-watcher.Errors:
			return err
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if event.Name == filepath.Dir(path) && event.Op&(fsnotify.Remove|fsnotify.Rename) != 0 {
				return fmt.Errorf("theme directory changed")
			}
		}
	}
}

// Forward only the locally generated keys. Never pass through image URLs or
// arbitrary native messages from a modified file.
func readTheme(path string) []byte {
	// Keep symlinks inside the palette directory, even when the file is replaced.
	f, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return nil
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 16384))
	var t theme
	if err != nil || json.Unmarshal(raw, &t) != nil || len(t.Colors) != len(roles) {
		return nil
	}
	if t.Properties.Scheme != "dark" && t.Properties.Scheme != "light" {
		return nil
	}
	for key := range roles {
		if !hexColor.MatchString(t.Colors[key]) {
			return nil
		}
	}
	payload, err := json.Marshal(t)
	if err != nil {
		return nil
	}
	return payload
}
