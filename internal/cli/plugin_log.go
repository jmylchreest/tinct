package cli

import (
	"bytes"
	"io"
	"sync"
)

// pluginLogWriter prefixes physical lines, including lines split across subprocess writes.
type pluginLogWriter struct {
	mu      sync.Mutex
	out     io.Writer
	prefix  string
	midLine bool
}

func (w *pluginLogWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := 0
	for len(p) > 0 {
		if !w.midLine {
			if _, err := io.WriteString(w.out, w.prefix); err != nil {
				return n, err
			}
		}
		line, rest, found := bytes.Cut(p, []byte{'\n'})
		if found {
			line = p[:len(line)+1]
		}
		count, err := w.out.Write(line)
		n += count
		w.midLine = count > 0 && line[count-1] != '\n'
		if err != nil {
			return n, err
		}
		if count != len(line) {
			return n, io.ErrShortWrite
		}
		p = rest
	}
	return n, nil
}
