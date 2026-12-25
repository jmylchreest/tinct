package recolour

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/jmylchreest/colophon/pkg/art"
	"github.com/jmylchreest/tinct/internal/colour"
	loader "github.com/jmylchreest/tinct/internal/image"
)

var inks = []colour.Role{"background", "foreground", "accent1", "accent2", "accent3", "accent4"}

func Palette(p *colour.CategorisedPalette) art.Palette {
	result := art.Palette{}
	for _, r := range inks {
		if c, ok := p.Get(r); ok {
			result[string(r)] = c.Hex
		}
	}
	return result
}

func Prompt(p *colour.CategorisedPalette) string {
	var parts []string
	for _, r := range inks {
		if c, ok := p.Get(r); ok {
			parts = append(parts, string(r)+" "+c.Hex)
		}
	}
	return " Match these colour roles: " + strings.Join(parts, ", ") + ". Do not print labels, colour codes or swatches."
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// artVersion identifies the colophon release that produced a cache entry. An
// upgrade can change extraction, masking or tuning, so entries record the
// release and anything from another one is rebuilt instead of reused.
var artVersion = colophonVersion()

func colophonVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	for _, dep := range info.Deps {
		if dep.Path != "github.com/jmylchreest/colophon" {
			continue
		}
		if dep.Replace != nil && dep.Replace.Version != "" {
			return dep.Replace.Version
		}
		return dep.Version
	}
	return "unknown"
}

// Write replaces a cache entry atomically, including on concurrent runs.
func Write(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".recolour-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

type source struct {
	Master  string            `json:"master"`
	SHA     string            `json:"sha256"`
	Art     string            `json:"art"`
	Palette art.Palette       `json:"palette"`
	Hashes  map[string]string `json:"mask_sha256"`
}

type Session struct {
	source
	dir   string
	data  []byte
	scene map[string][]byte
	tuner *art.Tuner
}

// Open derives the source independently of the destination palette. The
// directory version and the recorded art release cover extraction and mask
// algorithms, not render options.
func Open(path, root string, persist bool) (*Session, error) {
	path, err := filepath.Abs(loader.ExpandTilde(path))
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path) // #nosec G304 -- Wallpaper path supplied by the user
	if err != nil {
		return nil, err
	}
	sha := digest(data)
	dir := filepath.Join(root, "v1", sha)
	s := &Session{source: source{Master: path, SHA: sha, Art: artVersion}, dir: dir, data: data}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if cfg.Height <= 0 || cfg.Width <= 0 || cfg.Width > 16777216/cfg.Height {
		return nil, fmt.Errorf("unsupported wallpaper dimensions %dx%d", cfg.Width, cfg.Height)
	}
	if persist && s.loadMasks() {
		return s, nil
	}
	im, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if format != "png" && format != "jpeg" {
		var b bytes.Buffer
		if err := png.Encode(&b, im); err != nil {
			return nil, err
		}
		s.data = b.Bytes()
	}
	if err := s.extract(im); err != nil {
		return nil, err
	}
	return s.buildMasks(persist)
}

func (s *Session) extract(im image.Image) error {
	seed := int64(1)
	extractor, err := colour.NewExtractor(colour.AlgorithmKMeans, colour.ExtractorOptions{Seed: &seed})
	if err != nil {
		return err
	}
	raw, err := extractor.Extract(im, 16)
	if err != nil {
		return err
	}
	s.Palette = Palette(colour.Categorise(raw, colour.DefaultCategorisationConfig()))
	seen := map[string]bool{}
	for _, r := range inks {
		k := string(r)
		v := s.Palette[k]
		if seen[v] || v == "" {
			delete(s.Palette, k)
		}
		seen[v] = true
	}
	return nil
}

func (s *Session) buildMasks(persist bool) (*Session, error) {
	masks, err := art.Masks(s.data, s.Palette)
	if err != nil {
		return nil, err
	}
	s.scene, err = art.SceneMasks(s.data)
	if err != nil {
		return nil, err
	}
	s.tuner, err = art.NewTuner(s.data, masks, s.scene)
	if err != nil {
		return nil, err
	}
	if persist {
		if err := s.saveMasks(masks); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Session) loadMasks() bool {
	data, err := os.ReadFile(filepath.Join(s.dir, "source.json")) // #nosec G304 -- Cache path derived from the source digest
	var meta source
	if err != nil || json.Unmarshal(data, &meta) != nil || meta.SHA != s.SHA || meta.Art != s.Art || art.Validate(meta.Palette) != nil {
		return false
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(s.dir, name+".png")) // #nosec G304 -- Cache path derived from the source digest
		if err != nil || digest(b) != meta.Hashes[name] {
			return nil
		}
		return b
	}
	masks := map[string][]byte{}
	for name := range meta.Palette {
		masks[name] = read(name)
	}
	s.scene = map[string][]byte{}
	for _, name := range []string{exterior, interior, shadowKey} {
		s.scene[name] = read(name)
	}
	s.tuner, err = art.NewTuner(s.data, masks, s.scene)
	if err != nil {
		return false
	}
	s.Palette, s.Hashes = meta.Palette, meta.Hashes
	return true
}

type edition struct {
	source
	Target   art.Palette   `json:"target"`
	Options  Options       `json:"options"`
	Decision *art.Decision `json:"decision,omitempty"`
	Applied  art.Settings  `json:"applied"`
	ImageSHA string        `json:"image_sha256,omitempty"`
}

func (s *Session) Render(p *colour.CategorisedPalette, o Options, verbose bool) (string, error) {
	if err := o.Validate(); err != nil {
		return "", err
	}
	if o["scope"] == "none" || o.apply(art.Settings{Strength: 1}).Strength == 0 {
		return s.Master, nil
	}
	target := Palette(p)
	role := o["background_role"]
	if role == "" {
		role = "background"
	}
	bg, err := background(target, role)
	if err != nil {
		return "", err
	}
	for k := range target {
		if _, ok := s.Palette[k]; !ok {
			delete(target, k)
		}
	}
	meta := edition{source: s.source, Target: target, Options: o}
	// Version the rendering algorithm separately so a tuning change keeps the masks.
	request, err := json.Marshal([]any{1, meta, bg})
	if err != nil {
		return "", err
	}
	base := filepath.Join(s.dir, "edition-"+digest(request)[:24])
	if cachedEdition(base) {
		if verbose {
			fmt.Fprintf(os.Stderr, "Using cached wallpaper %s.png\n", base)
		}
		return base + ".png", nil
	}
	b, err := s.renderPixels(&meta, role, bg, verbose)
	if err != nil {
		return "", err
	}
	meta.ImageSHA = digest(b)
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return "", err
	}

	if err := Write(base+".png", b); err != nil {
		return "", err
	}
	if err := Write(base+".json", data); err != nil {
		return "", err
	}
	return base + ".png", nil
}

func (s *Session) saveMasks(masks map[string][]byte) error {
	s.Hashes = map[string]string{}
	for _, group := range []map[string][]byte{masks, s.scene} {
		for name, b := range group {
			s.Hashes[name] = digest(b)
			if err := Write(filepath.Join(s.dir, name+".png"), b); err != nil {
				return err
			}
		}
	}
	meta, err := json.MarshalIndent(s.source, "", "  ")
	if err != nil {
		return err
	}
	return Write(filepath.Join(s.dir, "source.json"), meta)
}

func cachedEdition(base string) bool {
	data, err := os.ReadFile(base + ".json") // #nosec G304 -- Cache path derived from the source digest
	var prior edition
	if err != nil || json.Unmarshal(data, &prior) != nil {
		return false
	}
	b, err := os.ReadFile(base + ".png") // #nosec G304 -- Cache path derived from the source digest
	return err == nil && digest(b) == prior.ImageSHA
}

func (s *Session) renderPixels(meta *edition, role string, bg color.RGBA, verbose bool) ([]byte, error) {
	o, target := meta.Options, meta.Target
	var err error
	var b []byte
	if o["scope"] == exterior {
		b, err = art.RenderExterior(s.data, s.scene[exterior], bg)
		meta.Applied = art.Settings{Exterior: 1}
	} else {
		mode := art.Tuning(o["tuning"])
		if mode == "" {
			mode = art.Auto
		}
		decision, e := s.tuner.FindTunedDefaults(mode, target, role)
		if e != nil {
			return nil, e
		}
		meta.Decision = &decision
		meta.Applied = o.apply(decision.Defaults)
		if verbose {
			applied, e := json.Marshal(meta.Applied)
			if e != nil {
				return nil, e
			}
			fmt.Fprintf(os.Stderr, "%s: %s, applied %s\n", decision.Strategy, decision.Reason, applied)
		}
		b, err = s.tuner.Render(target, role, meta.Applied)
		if err == nil && o["scope"] == interior {
			b, err = art.RenderInterior(s.data, b, s.scene[exterior])
		}
	}
	if err != nil {
		return nil, err
	}
	if trim := o["edge_trim"]; trim == "auto" && o["scope"] != interior {
		b, err = art.CleanEdgesPNG(b, s.scene[exterior], bg)
	} else if n, parseErr := strconv.Atoi(trim); parseErr == nil && n > 0 {
		b, err = art.TrimPNG(b, n)
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}

func background(target art.Palette, role string) (color.RGBA, error) {
	rgb, err := hex.DecodeString(strings.TrimPrefix(target[role], "#"))
	if err != nil || len(rgb) != 3 {
		return color.RGBA{}, fmt.Errorf("missing target colour %s", role)
	}
	return color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}, nil
}
