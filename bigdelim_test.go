package math

import (
	"math"
	"os"
	"testing"
)

// \big \Big \bigg \Bigg set a delimiter at a FIXED size, amsmath.sty \big@:
// \vcenter to <f>\big@size with f = 1.2, 1.8, 2.4, 3.0 and \big@size the font size,
// so the delimiter is f em tall (ht+dp) — the size-f variant of cmex, no more.
//
// The face's variants are not exactly f em: Latin Modern Math's third parenleft
// variant is 2.3992 em, a hair under 2.4. Taking "the first variant whose advance
// reaches f em" therefore skipped it for the 3.0 em one, and \bigg( came out 3.0 em
// where tectonic gives 2.4 em (go-tex/engine#968: 2205.03780 grew a page).
//
// The face is Latin Modern Math, the one the engine sets maths in; the default
// STIX Two Math has other variant sizes and is not the face that regressed.
//
// gotex:reference tectonic 0.17.0 -- \ht+\dp of $\bigg($ at 12pt: 28.80 (ht 17.40, dp 11.40), read from the log with \typeout{\the\ht0 \the\dp0}; likewise 14.40/21.60/28.80/36.00 for \big/\Big/\bigg/\Bigg
func TestBigDelimitersAreTheirNominalSize(t *testing.T) {
	data, err := os.ReadFile("testdata/latinmodern-math.otf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, px := range []int{10, 12} {
		for _, c := range []struct {
			cmd string
			em  float64
		}{{`\big`, 1.2}, {`\Big`, 1.8}, {`\bigg`, 2.4}, {`\Bigg`, 3.0}} {
			for _, delim := range []string{"(", ")", `[`, `\{`} {
				src := c.cmd + delim
				_, m, err := r.RenderSVGMetrics(src, px)
				if err != nil {
					t.Errorf("%s: %v", src, err)
					continue
				}
				want := c.em * float64(px)
				if got := m.Height + m.Depth; math.Abs(got-want) > 0.02*float64(px) {
					t.Errorf("%s at %dpt: ht+dp = %.3f, tectonic's fixed size is %.2f", src, px, got, want)
				}
			}
		}
	}
}
