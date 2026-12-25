package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// rgba is an sRGB colour with straight alpha. Channels are 0..1 floats derived
// from 8-bit integers, so every round trip through toInts is exact and the
// maths below matches what the OpenCode client computes while it converts a V1
// theme.
type rgba struct {
	r, g, b, a float64
}

// fromInts builds a colour from 8-bit channels, clamping like the client does.
func fromInts(r, g, b, a int) rgba {
	clamp := func(v int) int {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return v
	}
	return rgba{
		r: float64(clamp(r)) / 255,
		g: float64(clamp(g)) / 255,
		b: float64(clamp(b)) / 255,
		a: float64(clamp(a)) / 255,
	}
}

// fromHex parses #rgb, #rgba, #rrggbb and #rrggbbaa. The client falls back to
// magenta for anything else; we report an error so a broken template surfaces
// instead of silently tinting the theme.
func fromHex(s string) (rgba, error) {
	h := strings.TrimPrefix(s, "#")
	if len(h) == 3 || len(h) == 4 {
		var expanded strings.Builder
		for _, c := range h {
			expanded.WriteRune(c)
			expanded.WriteRune(c)
		}
		h = expanded.String()
	}
	if len(h) != 6 && len(h) != 8 {
		return rgba{}, fmt.Errorf("invalid hex colour %q", s)
	}
	channel := func(i int) (int, error) {
		v, err := strconv.ParseUint(h[i:i+2], 16, 8)
		if err != nil {
			return 0, fmt.Errorf("invalid hex colour %q", s)
		}
		return int(v), nil
	}
	r, err := channel(0)
	if err != nil {
		return rgba{}, err
	}
	g, err := channel(2)
	if err != nil {
		return rgba{}, err
	}
	b, err := channel(4)
	if err != nil {
		return rgba{}, err
	}
	a := 255
	if len(h) == 8 {
		if a, err = channel(6); err != nil {
			return rgba{}, err
		}
	}
	return fromInts(r, g, b, a), nil
}

// toInts returns the 8-bit channels. Every colour we build comes from integers
// or from an exact conversion, so rounding never loses information.
func (c rgba) toInts() [4]int {
	return [4]int{
		int(math.Round(c.r * 255)),
		int(math.Round(c.g * 255)),
		int(math.Round(c.b * 255)),
		int(math.Round(c.a * 255)),
	}
}

// hex renders the colour the way the client writes theme values: #rrggbb, with
// an alpha suffix only when the colour is not fully opaque.
func (c rgba) hex() string {
	i := c.toInts()
	s := fmt.Sprintf("#%02x%02x%02x", i[0], i[1], i[2])
	if i[3] != 255 {
		s += fmt.Sprintf("%02x", i[3])
	}
	return s
}

// hexOpaque renders the colour without its alpha channel, for consumers that
// document plain #rrggbb values.
func (c rgba) hexOpaque() string {
	i := c.toInts()
	return fmt.Sprintf("#%02x%02x%02x", i[0], i[1], i[2])
}

func (c rgba) equals(o rgba) bool {
	return c.toInts() == o.toInts()
}

// luminance is the cheap perceived brightness the client uses to tell light
// from dark and to pick a contrasting ink.
func (c rgba) luminance() float64 {
	return 0.299*c.r + 0.587*c.g + 0.114*c.b
}

// contrast is the WCAG contrast ratio between two colours, ignoring alpha. The
// client's readability guard compares text against generated surfaces with it.
func contrast(first, second rgba) float64 {
	relativeLuminance := func(c rgba) float64 {
		channel := func(v float64) float64 {
			if v <= 0.04045 {
				return v / 12.92
			}
			return math.Pow((v+0.055)/1.055, 2.4)
		}
		return 0.2126*channel(c.r) + 0.7152*channel(c.g) + 0.0722*channel(c.b)
	}
	a, b := relativeLuminance(first), relativeLuminance(second)
	return (math.Max(a, b) + 0.05) / (math.Min(a, b) + 0.05)
}

// oklab is a colour in OKLab with polar chroma and hue, matching the shape the
// client passes around: l and c are plain numbers, h is degrees in [0, 360).
type oklab struct {
	l, c, h float64
}

func srgbToLinear(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func linearToSRGB(v float64) float64 {
	if v <= 0.0031308 {
		return v * 12.92
	}
	return 1.055*math.Pow(v, 0.4166666666666667) - 0.055
}

// toOKLab converts an sRGB colour to OKLab. It reads the 8-bit channels so the
// result matches the client's conversion of the same colour exactly.
func toOKLab(c rgba) oklab {
	i := c.toInts()
	r := srgbToLinear(float64(i[0]) / 255)
	g := srgbToLinear(float64(i[1]) / 255)
	b := srgbToLinear(float64(i[2]) / 255)

	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)

	lightness := 0.2104542553*l + 0.793617785*m - 0.0040720468*s
	a := 1.9779984951*l - 2.428592205*m + 0.4505937099*s
	bb := 0.0259040371*l + 0.7827717662*m - 0.808675766*s

	hue := math.Atan2(bb, a) * 180 / math.Pi
	if hue < 0 {
		hue += 360
	}
	return oklab{l: lightness, c: math.Sqrt(a*a + bb*bb), h: hue}
}

// oklchToSRGB converts polar OKLab back to sRGB floats. The result can fall
// outside 0..1, which is what gamutMap checks for.
func oklchToSRGB(v oklab) (r, g, b float64) {
	n := v.c * math.Cos(v.h*math.Pi/180)
	d := v.c * math.Sin(v.h*math.Pi/180)
	l := v.l + 0.3963377774*n + 0.2158037573*d
	m := v.l - 0.1055613458*n - 0.0638541728*d
	s := v.l - 0.0894841775*n - 1.291485548*d
	l, m, s = l*l*l, m*m*m, s*s*s
	return linearToSRGB(4.0767416621*l - 3.3077115913*m + 0.2309699292*s),
		linearToSRGB(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s),
		linearToSRGB(-0.0041960863*l - 0.7034186147*m + 1.707614701*s)
}

func inGamut(v oklab) bool {
	r, g, b := oklchToSRGB(v)
	return r >= 0 && r <= 1 && g >= 0 && g <= 1 && b >= 0 && b <= 1
}

func wrap360(h float64) float64 {
	return math.Mod(math.Mod(h, 360)+360, 360)
}

// wrap180 maps a hue difference into [-180, 180) so interpolation takes the
// short way round the wheel.
func wrap180(h float64) float64 {
	return math.Mod(math.Mod(h, 360)+540, 360) - 180
}

// gamutMap keeps lightness and hue and reduces chroma until the colour fits in
// sRGB, which is how the client keeps generated hue scales printable.
func gamutMap(v oklab) oklab {
	n := oklab{l: clamp(v.l, 0, 1), c: math.Max(0, v.c), h: wrap360(v.h)}
	if inGamut(n) {
		return n
	}
	for i := 0; i < 24; i++ {
		candidate := oklab{l: n.l, c: n.c * math.Pow(0.9, float64(i+1)), h: n.h}
		if inGamut(candidate) {
			return candidate
		}
	}
	return oklab{l: n.l, c: 0, h: n.h}
}

// oklabToHex renders an OKLab colour as #rrggbb, gamut mapped.
func oklabToHex(v oklab) string {
	r, g, b := oklchToSRGB(gamutMap(v))
	byteHex := func(x float64) string {
		return fmt.Sprintf("%02x", int(math.Round(clamp(x, 0, 1)*255)))
	}
	return "#" + byteHex(r) + byteHex(g) + byteHex(b)
}

func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

// ansi16 is the client's table for the first sixteen indexed colours.
var ansi16 = [16]string{
	"#000000", "#800000", "#008000", "#808000",
	"#000080", "#800080", "#008080", "#c0c0c0",
	"#808080", "#ff0000", "#00ff00", "#ffff00",
	"#0000ff", "#ff00ff", "#00ffff", "#ffffff",
}

// xterm256 resolves a numeric V1 colour. tinct never emits numbers, but a
// custom template may, and the client accepts them.
func xterm256(n int) rgba {
	if n < 16 {
		if n < 0 {
			n = 0
		}
		c, err := fromHex(ansi16[n])
		if err != nil {
			return fromInts(0, 0, 0, 255)
		}
		return c
	}
	if n < 232 {
		i := n - 16
		level := func(v int) int {
			if v == 0 {
				return 0
			}
			return v*40 + 55
		}
		return fromInts(level(i/36), level((i/6)%6), level(i%6), 255)
	}
	if n < 256 {
		v := (n-232)*10 + 8
		return fromInts(v, v, v, 255)
	}
	return fromInts(0, 0, 0, 255)
}
