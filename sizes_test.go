package math

import (
	gomath "math"
	"testing"

	"github.com/go-opentype/opentype"
)

// TeX sets a formula in three fonts, \textfont, \scriptfont and \scriptscriptfont
// (tex.web §699-§703, TeXbook ch. 17), and LaTeX gives them per class size with
// \DeclareMathSizes (fontmath.ltx): 10/7/5 at 10pt, 10.95/8/6 at the 11pt class,
// 12/8/6 at 12pt. Sizes carries that triple, and the text size may be fractional.
//
// gotex:reference tectonic 0.17.0 -- \wd0 \ht0 \dp0 of \hbox{$x^{n}_{k}$} / \hbox{$\frac{a}{b}$} in \documentclass[Npt]{article}, read from the log with \typeout:
// 10pt 11.1586/6.6428/2.83209 and 6.73764/6.9512/3.44841; 11pt 11.9157/7.4181/3.18181 and 6.91487/7.7558/3.776; 12pt 12.3345/7.79915/2.9666 and 6.91487/8.16922/4.13809.
// The 11pt and 12pt frac widths are equal (6.91487): both set a and b in cmmi8 at 8pt, and
// the 10pt one (6.73764) in cmmi7 at 7pt. Scripts at 11pt are 8pt, not 7pt, and not 7.7pt.
var sizeTriples = []struct {
	name string
	sz   Sizes
}{
	{"10pt", Sizes{Text: 10, Script: 7, ScriptScript: 5}},
	{"10.95pt", Sizes{Text: 10.95, Script: 8, ScriptScript: 6}},
	{"12pt", Sizes{Text: 12, Script: 8, ScriptScript: 6}},
}

func sizedWidth(t *testing.T, r *Renderer, tex string, sz Sizes) float64 {
	t.Helper()
	_, m, err := r.RenderSVGMetricsSizes(tex, sz)
	if err != nil {
		t.Fatalf("%s: %v", tex, err)
	}
	return m.Width
}

// per-em advances of the pieces below, measured at an arbitrary script size (20) that
// belongs to none of the triples, so the expected value cannot agree with a wrong size.
// A superscript is set in the script font: x^{n} is wider than x by the advance of n
// at EXACTLY Script, plus \scriptspace, so the added width per em of Script is the
// same for every triple. Likewise the scripts of a script, at ScriptScript.
func TestSizesSetScriptsAtTheDeclaredSizes(t *testing.T) {
	r := newRenderer(t)
	add := func(sup, base string, sz Sizes) float64 {
		return sizedWidth(t, r, sup, sz) - sizedWidth(t, r, base, sz) - DefaultScriptSpace
	}
	ref := Sizes{Text: 10, Script: 20, ScriptScript: 40}
	kS := add(`x^{n}`, `x`, ref) / ref.Script
	kSS := add(`x^{y^{n}}`, `x^{y}`, ref) / ref.ScriptScript
	for _, c := range sizeTriples {
		if got, want := add(`x^{n}`, `x`, c.sz)/c.sz.Script, kS; gomath.Abs(got-want) > 1e-6 {
			t.Errorf("%s: x^{n} adds %.6f em of script size %v, want %.6f", c.name, got, c.sz.Script, want)
		}
		if got, want := add(`x^{y^{n}}`, `x^{y}`, c.sz)/c.sz.ScriptScript, kSS; gomath.Abs(got-want) > 1e-6 {
			t.Errorf("%s: x^{y^{n}} adds %.6f em of scriptscript size %v, want %.6f", c.name, got, c.sz.ScriptScript, want)
		}
	}
}

// \frac{a}{b} in text style sets its parts in script style (rule 15b), so its width is
// the wider part at Script plus the two null delimiters (0.12 em of the TEXT size each).
func TestSizesSetFractionPartsAtScriptSize(t *testing.T) {
	r := newRenderer(t)
	parts := func(sz Sizes) float64 {
		return sizedWidth(t, r, `\frac{a}{b}`, sz) - 2*0.12*sz.Text
	}
	ref := Sizes{Text: 10, Script: 20, ScriptScript: 40}
	k := parts(ref) / ref.Script
	for _, c := range sizeTriples {
		if got := parts(c.sz) / c.sz.Script; gomath.Abs(got-k) > 1e-6 {
			t.Errorf("%s: \\frac{a}{b} parts are %.6f em of script size %v, want %.6f", c.name, got, c.sz.Script, k)
		}
	}
}

// The text size is not rounded: 10.95 sets x at 10.95, not 11. A glyph advance is
// linear in the size, so the width per point is the same at every size.
func TestSizesKeepAFractionalTextSize(t *testing.T) {
	r := newRenderer(t)
	k := sizedWidth(t, r, `x`, Sizes{Text: 10}) / 10
	if got := sizedWidth(t, r, `x`, Sizes{Text: 10.95, Script: 8, ScriptScript: 6}) / 10.95; gomath.Abs(got-k) > 1e-9 {
		t.Errorf("x at 10.95pt is %.6f em wide, want %.6f", got, k)
	}
}

// With no triple the sizes are derived from the font's percentages as they always
// were: Sizes{Text: n} is RenderSVGMetrics(n), whole sizes truncated.
func TestSizesDefaultIsUnchanged(t *testing.T) {
	r := newRenderer(t)
	for _, n := range []int{8, 10, 11, 12, 14} {
		for _, tex := range []string{`x^{n}_{k}`, `\frac{a}{b}`, `x^{y^{n}}`} {
			_, old, err := r.RenderSVGMetrics(tex, n)
			if err != nil {
				t.Fatal(err)
			}
			_, now, err := r.RenderSVGMetricsSizes(tex, Sizes{Text: float64(n)})
			if err != nil {
				t.Fatal(err)
			}
			if old != now {
				t.Errorf("%s at %d: RenderSVGMetrics %+v, Sizes{Text} %+v", tex, n, old, now)
			}
		}
	}
}

// A radical's degree is set in scriptscript style straight from the text style
// (latex.ltx:11187), so scriptScriptSize of the TEXT size is the third font.
func TestSizesScriptScriptOfTheTextSizeIsTheThirdFont(t *testing.T) {
	r := newRenderer(t)
	for _, c := range sizeTriples {
		e := &engine{font: r.font, upem: float64(r.font.UnitsPerEm()), gc: r.gc, sizes: c.sz}
		if got := e.scriptScriptSize(c.sz.Text); got != c.sz.ScriptScript {
			t.Errorf("%s: scriptScriptSize(%v) = %v, want %v", c.name, c.sz.Text, got, c.sz.ScriptScript)
		}
		if got := e.scriptSize(c.sz.Script); got != c.sz.ScriptScript {
			t.Errorf("%s: the script of the script size is %v, want %v", c.name, got, c.sz.ScriptScript)
		}
	}
}

// The display-style entry point takes the triple too.
func TestSizesDisplayEntryPointTakesTheTriple(t *testing.T) {
	r := newRenderer(t)
	w := func(tex string, sz Sizes) float64 {
		_, m, err := r.RenderDisplaySVGMetricsSizes(tex, sz)
		if err != nil {
			t.Fatal(err)
		}
		return m.Width
	}
	add := func(sz Sizes) float64 { return w(`x^{n}`, sz) - w(`x`, sz) - DefaultScriptSpace }
	ref := Sizes{Text: 10, Script: 20, ScriptScript: 40}
	k := add(ref) / ref.Script
	for _, c := range sizeTriples {
		if got := add(c.sz) / c.sz.Script; gomath.Abs(got-k) > 1e-6 {
			t.Errorf("%s: display x^{n} adds %.6f em of script size %v, want %.6f", c.name, got, c.sz.Script, k)
		}
	}
}

// A fractional text size with no triple derives the script sizes exactly from the
// font's percentages (a whole size truncates, as it always has).
func TestSizesFractionalDerivedIsExact(t *testing.T) {
	r := newRenderer(t)
	e := &engine{font: r.font, upem: float64(r.font.UnitsPerEm()), gc: r.gc}
	f := e.face(10.95)
	pct, pctSS := f.MathConstant(opentype.ScriptPercentScaleDown), f.MathConstant(opentype.ScriptScriptPercentScaleDown)
	if got, want := e.scriptSize(10.95), 10.95*float64(pct)/100; gomath.Abs(got-want) > 1e-12 {
		t.Errorf("scriptSize(10.95) = %v, want %v", got, want)
	}
	if got, want := e.scriptScriptSize(10.95), 10.95*float64(pctSS)/100; gomath.Abs(got-want) > 1e-12 {
		t.Errorf("scriptScriptSize(10.95) = %v, want %v", got, want)
	}
}
