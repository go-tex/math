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
