package math

import (
	gomath "math"
	"os"
	"testing"
)

// \\[<dim>] after a row of an array. array.sty \@xargarraycr puts a \vrule of depth
// \dp\@arstrutbox + <dim> into the row, so what it sets is the row's depth, not an
// addition to it: at 10pt a two-row array is 24.00 tall, \\[5pt] makes it 29.00,
// \\[1pt] 25.00, \\[-3pt] 21.00. Left alone, the "[5pt]" was typeset as text at the
// start of the next row (go-tex/engine#968, 2403.10748 cases).
//
// amsmath's aligned adds the dimension to the pitch instead (\math@cr), 20.00 for
// \\[20pt].
//
// gotex:reference tectonic 0.17.0 -- \ht+\dp of $\begin{array}{c}a\\[<d>]b\end{array}$ at 10pt: none 24.00, [5pt] 29.00, [20pt] 44.00, [1pt] 25.00, [0pt] 24.00, [-3pt] 21.00; three rows a\\[5pt]b\\[7pt]c 48.00; aligned at 12pt: [20pt] adds exactly 20.00 (52.00 against 32.00)
func TestRowSkipFollowsArraySemantics(t *testing.T) {
	data, err := os.ReadFile("testdata/latinmodern-math.otf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(data)
	if err != nil {
		t.Fatal(err)
	}
	total := func(src string, px int) float64 {
		t.Helper()
		_, m, err := r.RenderSVGMetrics(src, px)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		return m.Height + m.Depth
	}
	for _, c := range []struct {
		src  string
		want float64
	}{
		{`\begin{array}{c}a\\b\end{array}`, 24},
		{`\begin{array}{c}a\\[5pt]b\end{array}`, 29},
		{`\begin{array}{c}a\\[20pt]b\end{array}`, 44},
		{`\begin{array}{c}a\\[1pt]b\end{array}`, 25},
		{`\begin{array}{c}a\\[0pt]b\end{array}`, 24},
		{`\begin{array}{c}a\\[-3pt]b\end{array}`, 21},
		{`\begin{array}{c}a\\[5pt]b\\[7pt]c\end{array}`, 48},
	} {
		if got := total(c.src, 10); gomath.Abs(got-c.want) > 0.05 {
			t.Errorf("%s: ht+dp = %.3f, tectonic %.2f", c.src, got, c.want)
		}
	}
	// aligned is additive.
	base := total(`\begin{aligned}a\\b\end{aligned}`, 12)
	if got := total(`\begin{aligned}a\\[20pt]b\end{aligned}`, 12) - base; gomath.Abs(got-20) > 0.05 {
		t.Errorf("aligned \\\\[20pt] adds %.3f, tectonic adds 20.00", got)
	}
}
