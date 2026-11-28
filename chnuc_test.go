package math

import "testing"

// tex.web §756 gives a character nucleus shift_up = 0, so its superscript sits at
// the font's superscript shift whatever the character's height; only a composite
// nucleus is measured against sup_drop. \nabla (6.83pt tall) and x (4.31pt) carry
// the same S at the same height, where measuring the character put S 0.7pt higher
// on \nabla. A grouped nucleus is composite and does keep the drop.
func TestCharacterNucleusIgnoresItsHeightForTheSuperscript(t *testing.T) {
	r := newRenderer(t)
	h := func(tex string) float64 {
		t.Helper()
		_, m, err := r.RenderSVGMetrics(tex, 10)
		if err != nil {
			t.Fatalf("%s: %v", tex, err)
		}
		return m.Height
	}
	if a, b := h(`\nabla^S`), h(`x^S`); a < b-0.01 || a > b+0.01 {
		t.Errorf(`\nabla^S is %.3fpt tall, x^S %.3fpt: the character's height moved the script`, a, b)
	}
	if a, b := h(`{\nabla\nabla}^S`), h(`\nabla^S`); a <= b {
		t.Errorf(`{\nabla\nabla}^S (%.3fpt) must keep its sup_drop and stay above \nabla^S (%.3fpt)`, a, b)
	}
}

// tex.web §1186: a group whose list is one ord noad with empty scripts is replaced
// by that noad's nucleus, so {I}^c gets the scripts of I^c, while a group of two
// atoms keeps the composite rule.
func TestSingleCharacterGroupCollapsesToItsNucleus(t *testing.T) {
	r := newRenderer(t)
	h := func(tex string) float64 {
		t.Helper()
		_, m, err := r.RenderSVGMetrics(tex, 10)
		if err != nil {
			t.Fatalf("%s: %v", tex, err)
		}
		return m.Height
	}
	if a, b := h(`{I}^c`), h(`I^c`); a != b {
		t.Errorf(`{I}^c is %.3fpt tall, I^c %.3fpt`, a, b)
	}
	// Not collapsed: no script after the group, a non-ord character, two atoms.
	for _, tex := range []string{`{I}`, `{I}c`, `{+}^a`, `{Ic}^a`, `{I`} {
		if _, _, err := r.RenderSVGMetrics(tex, 10); err != nil && tex != `{I` {
			t.Errorf("%s: %v", tex, err)
		}
	}
}

// make_op (tex.web §749) turns an operator nucleus into a sub_box, so §756 gives
// \int the sup_drop rule that a character does not get: its superscript rides
// on the operator's height. Marking the glyph a character lost 1.8pt on
// $\int_0^1 f(x)\,dx$ against tectonic.
func TestOperatorNucleusKeepsItsSupDrop(t *testing.T) {
	r := newRenderer(t)
	h := func(tex string) float64 {
		t.Helper()
		_, m, err := r.RenderSVGMetrics(tex, 10)
		if err != nil {
			t.Fatalf("%s: %v", tex, err)
		}
		return m.Height
	}
	if a, b := h(`\int^S`), h(`\nabla^S`); a <= b {
		t.Errorf(`\int^S (%.3fpt) must keep its sup_drop and stay above \nabla^S (%.3fpt)`, a, b)
	}
}
