package math

import (
	"math"
	"os"
	"testing"
)

// A subscript with no superscript drops by sub1, not sub2: tex.web §757 against
// §759. Latin Modern Math's SubscriptShiftDown (0.247em) is cmsy10's sub2, the drop
// used when a superscript is present as well; sub1 is 0.15em. With sub2 for every
// subscript, t_{p} sank ~1pt too far, which made \left(t_{p}\right) pick the next
// delimiter variant (depth 3.83 against 2.86) and widened \left(t_{comp},t_{comm}\right)
// by 1.4pt: go-tex/engine#968, 2209.13768 grew a page.
//
// gotex:reference tectonic 0.17.0 -- at 10pt, \ht0 \dp0 of $t_{c}$ 6.15079pt 1.49998pt, of $t_{p}$ 6.15079pt 2.86108pt, of $\left(t_{p}\right)$ 7.5pt 2.86108pt, and \wd0 of $\left(t_{comp},t_{comm}\right)$ 60.89706pt, read from the log with \typeout
func TestLoneSubscriptDropsBySubOne(t *testing.T) {
	data, err := os.ReadFile("testdata/latinmodern-math.otf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		src     string
		d, w, h float64
	}{
		{`t_{c}`, 1.49998, 0, 0},
		{`t_{p}`, 2.86108, 0, 0},
		{`\left(t_{p}\right)`, 2.86108, 0, 7.5},
		{`\left(t_{comp},t_{comm}\right)`, 2.86108, 60.89706, 7.5},
	} {
		_, m, err := r.RenderSVGMetrics(c.src, 10)
		if err != nil {
			t.Errorf("%s: %v", c.src, err)
			continue
		}
		if math.Abs(m.Depth-c.d) > 0.1 { // a glyph's overshoot differs between cmmi and Latin Modern
			t.Errorf("%s: depth %.3f, tectonic %.3f", c.src, m.Depth, c.d)
		}
		if c.h != 0 && math.Abs(m.Height-c.h) > 0.05 {
			t.Errorf("%s: height %.3f, tectonic %.3f", c.src, m.Height, c.h)
		}
		if c.w != 0 && math.Abs(m.Width-c.w) > 0.1 {
			t.Errorf("%s: width %.3f, tectonic %.3f", c.src, m.Width, c.w)
		}
	}
}
