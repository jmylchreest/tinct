package cli

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"testing"

	"github.com/jmylchreest/tinct/internal/colour"
	"github.com/jmylchreest/tinct/internal/plugin/manager"
	plugintest "github.com/jmylchreest/tinct/internal/plugin/output/shared/testing"
)

// Exercise built-in outputs through the same writer interface as generate.
// Enabling diagnostics must preserve every rendered file.
func TestOutputDiagnosticsPreserveGeneratedFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_DATA_HOME", home)
	wallpaper, err := filepath.Abs("../../testdata/abstract-swirls.jpg")
	if err != nil {
		t.Fatal(err)
	}
	theme := colour.NewThemeData(plugintest.CreateTestPalette(colour.ThemeDark), wallpaper, wallpaper, "tinct")
	for name, p := range manager.NewBuilder().Build().AllOutputPlugins() {
		t.Run(name, func(t *testing.T) {
			diag, ok := p.(interface {
				SetVerbose(bool)
				SetLogWriter(io.Writer)
			})
			if !ok {
				t.Skip("no configurable diagnostics")
			}
			quiet, quietErr := p.Generate(theme)
			var logs bytes.Buffer
			diag.SetLogWriter(&pluginLogWriter{out: &logs, prefix: "Log " + name + "  "})
			diag.SetVerbose(true)
			verbose, err := p.Generate(theme)
			if fmt.Sprint(err) != fmt.Sprint(quietErr) {
				t.Fatalf("verbose error %v, quiet error %v", err, quietErr)
			}
			if len(quiet) != len(verbose) {
				t.Fatalf("file count %d, want %d", len(verbose), len(quiet))
			}
			for file, want := range quiet {
				got, exists := verbose[file]
				// Markdown embeds a fresh generation timestamp. Its filenames are stable.
				if !exists || (name != "markdown" && !bytes.Equal(got, want)) {
					t.Errorf("verbose mode changed %s", file)
				}
			}
			for line := range bytes.SplitSeq(bytes.TrimSuffix(logs.Bytes(), []byte("\n")), []byte("\n")) {
				if len(line) > 0 && !bytes.HasPrefix(line, []byte("Log "+name+"  ")) {
					t.Fatalf("unattributed log %q", line)
				}
			}
		})
	}
}
