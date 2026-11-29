package math

import "testing"

// \vcenter centres a box on the math axis (tex.web §736 make_vcenter): with
// v = h+d, height = axis + v/2 and depth = v - height. The default face (STIX Two
// Math) has a 2.58pt axis at 10pt; Latin Modern Math's 2.5pt gives ht 7.5 / dp 2.5
// for a 10pt-tall depthless rule, which is the same formula.
func TestVcenter(t *testing.T) {
	r := newRenderer(t)
	e := &engine{font: r.font, upem: float64(r.font.UnitsPerEm()), gc: r.gc}
	axis := e.axis(10)
	near := func(a, b float64) bool { return a-b < 0.02 && b-a < 0.02 }
	for _, c := range []struct {
		src   string
		wantW float64
	}{
		{`\vcenter{\rule{1pt}{10pt}}`, 1},
		{`\vcenter{\hbox{\rule{1pt}{10pt}}}`, 1},
		{`\vcenter{\rule[-4pt]{3pt}{10pt}}`, 3}, // v = 10 still: height 6 + depth 4
	} {
		_, m, err := r.RenderSVGMetrics(c.src, 10)
		if err != nil {
			t.Errorf("%s: %v", c.src, err)
			continue
		}
		if !near(m.Width, c.wantW) || !near(m.Height, axis+5) || !near(m.Depth, 5-axis) {
			t.Errorf("%s: w=%.2f h=%.2f d=%.2f, want %.2f/%.2f/%.2f",
				c.src, m.Width, m.Height, m.Depth, c.wantW, axis+5, 5-axis)
		}
	}
	if _, _, err := r.RenderSVGMetrics(`\vcenter`, 10); err == nil {
		t.Error(`\vcenter without a body must be an error`)
	}
}
