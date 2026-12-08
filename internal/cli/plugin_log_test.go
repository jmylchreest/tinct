package cli

import (
	"bytes"
	"io"
	"testing"
)

func TestPluginLogWriter(t *testing.T) {
	var out bytes.Buffer
	writer := &pluginLogWriter{out: &out, prefix: "  Log  zed  "}
	for _, part := range []string{"first", " line\n  nested\n", "\n", "last\n"} {
		if n, err := io.WriteString(writer, part); err != nil || n != len(part) {
			t.Fatalf("write = %d, %v", n, err)
		}
	}
	want := "  Log  zed  first line\n  Log  zed    nested\n  Log  zed  \n  Log  zed  last\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}
