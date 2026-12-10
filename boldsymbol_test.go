// Copyright (c) the go-tex/math authors.
// SPDX-License-Identifier: BSD-3-Clause

package math

import (
	"regexp"
	"strings"
	"testing"
)

var inkRe = regexp.MustCompile(`d="[^"]*"|translate\([^)]*\)|width="[^"]*"`)

// ink is what an SVG draws and where: its glyph outlines, its non-trivial
// offsets and its width. An extra empty group around the same ink (a braced
// argument) does not change it, so two spellings of one formula compare equal.
func ink(t *testing.T, r *Renderer, tex string) string {
	t.Helper()
	var keep []string
	for _, m := range inkRe.FindAllString(mustRender(t, r, tex), -1) {
		if m != "translate(0,0)" {
			keep = append(keep, m)
		}
	}
	return strings.Join(keep, "|")
}

// In the bold math version bm.dtx (and amsbsy.dtx, \boldsymbol being
// \mathversion{bold}) make a \mathchar symbol take the bold family's slot: the
// lowercase Greek letters and \partial come out bold italic, the capitals and
// \nabla bold upright. The symbol table ignored the active alphabet, so
// \boldsymbol{\alpha} stayed light while \boldsymbol{x} was already bold.
//
// The code points are asserted, not a rendered width: two faces can share one.
func TestBoldSymbolRuneIsTheUnicodeBoldForm(t *testing.T) {
	for _, c := range []struct {
		in, want rune
		what     string
	}{
		{'α', 0x1D736, `\alpha, first bold italic lowercase`},
		{'ω', 0x1D74E, `\omega, last of the contiguous run`},
		{'ς', 0x1D747, `\varsigma, inside the run`},
		{'∂', 0x1D74F, `\partial`},
		{'ϵ', 0x1D750, `\epsilon, lunate`},
		{'ϑ', 0x1D751, `\vartheta`},
		{'ϰ', 0x1D752, `\varkappa`},
		{'ϕ', 0x1D753, `\phi`},
		{'ϱ', 0x1D754, `\varrho`},
		{'ϖ', 0x1D755, `\varpi`},
		{'Α', 0x1D6A8, `Alpha, first bold upright capital`},
		{'Ω', 0x1D6C0, `\Omega, last capital`},
		{'Γ', 0x1D6AA, `\Gamma`},
		{'∇', 0x1D6C1, `\nabla, bold upright`},
		{'=', '=', `a relation has no bold form`},
		{'∞', '∞', `\infty has none either`},
		{'a', 'a', `a Latin letter is the alphabet's business, not the symbol table's`},
	} {
		if got := boldSymbolRune(c.in); got != c.want {
			t.Errorf("%s: U+%04X -> U+%04X, want U+%04X", c.what, c.in, got, c.want)
		}
	}
	// The neighbours just outside each run must stay put.
	for _, r := range []rune{0x3B0, 0x3CA, 0x390, 0x3AA} {
		if got := boldSymbolRune(r); got != r {
			t.Errorf("U+%04X outside the Greek runs moved to U+%04X", r, got)
		}
	}
}

// \boldsymbol{...} on a symbol-table entry must draw the bold code point, in
// every context the style travels through, and nothing else may move.
func TestBoldsymbolBoldensSymbolTableEntries(t *testing.T) {
	r := newRenderer(t)
	for _, c := range []struct{ tex, want string }{
		{`\boldsymbol{\alpha}`, "\U0001D736"},
		{`\boldsymbol\alpha`, "\U0001D736"},
		{`\mathbfit{\Gamma}`, "\U0001D6AA"},
		{`\mathbold{\nabla\partial}`, "\U0001D6C1\U0001D74F"},
		{`\boldsymbol{\phi\epsilon}`, "\U0001D753\U0001D750"},
		// the style is carried into scripts, roots, fractions and matrices
		{`\boldsymbol{\alpha^{\alpha^{\alpha}}}`, "\U0001D736^{\U0001D736^{\U0001D736}}"},
		{`\boldsymbol{\alpha_{\alpha_{\alpha}}}`, "\U0001D736_{\U0001D736_{\U0001D736}}"},
		{`\boldsymbol{\sqrt{\alpha}}`, "\\sqrt{\U0001D736}"},
		{`\boldsymbol{\frac{\alpha}{\alpha}}`, "\\frac{\U0001D736}{\U0001D736}"},
		{`\boldsymbol{\frac{\frac{\alpha}{\alpha}}{\alpha}}`, "\\frac{\\frac{\U0001D736}{\U0001D736}}{\U0001D736}"},
		{`\boldsymbol{\begin{matrix}\alpha\end{matrix}}`, "\\begin{matrix}\U0001D736\\end{matrix}"},
		{`\boldsymbol{\binom{\alpha}{\alpha}}`, "\\binom{\U0001D736}{\U0001D736}"},
	} {
		if got, want := ink(t, r, c.tex), ink(t, r, c.want); got != want {
			t.Errorf("%s does not render as %q", c.tex, c.want)
		}
	}
	// Outside the bold version nothing changes: \mathbf leaves Greek alone, as in LaTeX.
	if ink(t, r, `\mathbf{\alpha}`) != ink(t, r, `\alpha`) {
		t.Errorf(`\mathbf{\alpha} must stay light`)
	}
	if ink(t, r, `\alpha`) == ink(t, r, `\boldsymbol{\alpha}`) {
		t.Errorf(`\boldsymbol{\alpha} drew the light glyph`)
	}
	// The bold version ends with its group.
	if got, want := ink(t, r, `\boldsymbol{x}\alpha`), ink(t, r, "\U0001D499\\alpha"); got != want {
		t.Errorf(`\alpha after the group must be light`)
	}
}

// In the bold math version \mathrm is bold roman: bm.dtx sets \bm{\mathrm{g}}
// upright bold, not light.
func TestMathrmInsideBoldsymbolIsBoldRoman(t *testing.T) {
	r := newRenderer(t)
	if got, want := ink(t, r, `\boldsymbol{\mathrm{g}}`), ink(t, r, `\mathbf{g}`); got != want {
		t.Errorf(`\boldsymbol{\mathrm{g}} is not \mathbf{g}`)
	}
	if ink(t, r, `\mathrm{g}`) == ink(t, r, `\mathbf{g}`) {
		t.Errorf(`\mathrm{g} outside the bold version must stay light`)
	}
}
