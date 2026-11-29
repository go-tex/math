package math

import (
	gomath "math"
	"testing"
)

// tex.web §756-§759 (make_scripts): every script box x gets
// width(x) := width(x) + script_space, in the sub-only (§757), sup-only (§758) and
// both (§759) cases. \scriptspace is a dimen parameter (§247), 0.5pt in plain TeX
// and LaTeX. y_k measured 9.149pt here against tectonic's 9.823pt; this half-point
// is part of that gap (the rest is the font's ssty alternate, left alone).
//
// gotex:reference tex.web -- §756-§759 make_scripts add \scriptspace, 0.5pt in plain TeX and LaTeX (go-tex/engine#677)
func TestScriptSpaceFollowsEveryScript(t *testing.T) {
	r := newRenderer(t)
	zero := r.WithScriptSpace(0)
	width := func(r *Renderer, tex string) float64 {
		t.Helper()
		_, m, err := r.RenderSVGMetrics(tex, 10)
		if err != nil {
			t.Fatalf("%s: %v", tex, err)
		}
		return m.Width
	}
	for _, tex := range []string{`y_k`, `y^k`, `y_k^k`, `y^{k}_{k}`, `y'`, `{yy}_k`} {
		old, now := width(zero, tex), width(r, tex)
		if d := now - old; gomath.Abs(d-0.5) > 1e-6 {
			t.Errorf("%s: %.4fpt with \\scriptspace=0pt, %.4fpt by default: grew %.4fpt, want exactly 0.5pt", tex, old, now, d)
		}
	}
	// A formula with no script is untouched, and so is a limit-style operator
	// (§750 stacks the limits and never reaches make_scripts).
	for _, tex := range []string{`y`, `\sum`} {
		if a, b := width(zero, tex), width(r, tex); a != b {
			t.Errorf("%s: %.4fpt vs %.4fpt: \\scriptspace moved a formula with no scripts", tex, a, b)
		}
	}
	if a, b := width(zero, `\displaystyle\sum_k`), width(r, `\displaystyle\sum_k`); a != b {
		t.Errorf("limits: %.4fpt vs %.4fpt: \\scriptspace must not touch stacked limits", a, b)
	}
}

// \scriptspace is a parameter: a larger one grows the width by exactly that much,
// and the receiver is not altered by WithScriptSpace.
func TestScriptSpaceIsAParameter(t *testing.T) {
	r := newRenderer(t)
	w := func(r *Renderer) float64 {
		t.Helper()
		_, m, err := r.RenderSVGMetrics(`y_k`, 10)
		if err != nil {
			t.Fatal(err)
		}
		return m.Width
	}
	base := w(r.WithScriptSpace(0))
	if d := w(r.WithScriptSpace(2)) - base; gomath.Abs(d-2) > 1e-6 {
		t.Errorf("\\scriptspace=2pt grew y_k by %.4fpt, want 2", d)
	}
	if d := w(r) - base; gomath.Abs(d-DefaultScriptSpace) > 1e-6 {
		t.Errorf("the receiver changed: default grew y_k by %.4fpt, want %.1f", d, DefaultScriptSpace)
	}
}
