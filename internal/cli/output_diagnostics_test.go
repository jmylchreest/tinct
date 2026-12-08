package cli

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jmylchreest/tinct/internal/colour"
	"github.com/jmylchreest/tinct/internal/plugin/manager"
	"github.com/jmylchreest/tinct/internal/plugin/output/kitty"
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

func TestKittyVerboseTemplateDiagnostic(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := kitty.New()
	var logs bytes.Buffer
	execution := pluginExecution{plugin: p, nameWidth: len(p.Name())}
	p.SetLogWriter(&pluginLogWriter{out: &logs, prefix: execution.rowPrefix("Log")})
	p.SetVerbose(true)
	theme := colour.NewThemeData(plugintest.CreateTestPalette(colour.ThemeDark), "", "", "")
	files, err := p.Generate(theme)
	if err != nil {
		t.Fatal(err)
	}
	if len(files["tinct.conf"]) == 0 {
		t.Fatal("expected a rendered tinct.conf")
	}
	for line := range strings.SplitSeq(logs.String(), "\n") {
		if strings.Join(strings.Fields(line), " ") == "Log kitty Using default embedded template: tinct.conf.tmpl" {
			return
		}
	}
	t.Fatalf("missing labelled Kitty template-load diagnostic in %q", logs.String())
}
