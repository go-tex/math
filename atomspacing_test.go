package math

import (
	gomath "math"
	"slices"
	"strings"
	"testing"
)

// At 18px one mu is one pixel, so what a formula is wider than its parts, each
// set alone, is its inter-atom space in mu.
func interAtomMu(t *testing.T, r *Renderer, tex string, parts ...string) float64 {
	t.Helper()
	width := func(s string) float64 {
		_, m, err := r.RenderSVGMetrics(s, 18)
		if err != nil {
			t.Fatalf("render(%q): %v", s, err)
		}
		return m.Width
	}
	mu := width(tex)
	for _, p := range parts {
		mu -= width(p)
	}
	return mu
}

func TestBinaryOperatorAndSpaceSpacing(t *testing.T) {
	r := newRenderer(t)
	for _, c := range []struct {
		tex   string
		parts []string
		mu    float64
	}{
		// §729: no right operand, so the operator is ordinary.
		{`a+)`, []string{`a`, `+`, `)`}, 0},
		{`a+]`, []string{`a`, `+`, `]`}, 0},
		{`a+,`, []string{`a`, `+`, `,`}, 0},
		{`a+=`, []string{`a`, `+`, `=`}, 5},
		{`a+`, []string{`a`, `+`}, 0},
		{`b=a+`, []string{`b`, `=`, `a`, `+`}, 10},
		{`a+\,`, []string{`a`, `+`, `\,`}, 0},
		{`a+\,)`, []string{`a`, `+`, `\,`, `)`}, 0},
		{`\left(a+\right)`, []string{`\left(a\right)`, `+`}, 0},
		// §761: a space is no atom. It neither takes inter-atom space nor hides
		// the atom on its left.
		{`a=\,-b`, []string{`a`, `=`, `\,`, `-`, `b`}, 10},
		{`a=\,`, []string{`a`, `=`, `\,`}, 5},
		{`=\,=`, []string{`=`, `\,`, `=`}, 0},
		{`\,+a`, []string{`\,`, `+`, `a`}, 0},
		// No atom before the relation, so no space either.
		{`\,=a`, []string{`\,`, `=`, `a`}, 5},
		{`\,++x`, []string{`\,`, `+`, `+`, `x`}, 8},
		{`a\mkern3mu=b`, []string{`a`, `\mkern3mu`, `=`, `b`}, 10},
		{`a=\mskip3mu-b`, []string{`a`, `=`, `\mskip3mu`, `-`, `b`}, 10},
		{`a=~-b`, []string{`a`, `=`, `~`, `-`, `b`}, 10},
		{`a=\!-b`, []string{`a`, `=`, `\!`, `-`, `b`}, 10},
		{`a+\allowbreak)`, []string{`a`, `+`, `)`}, 0},

		// None of the above: unchanged.
		{`a+b`, []string{`a`, `+`, `b`}, 8},
		{`a=b`, []string{`a`, `=`, `b`}, 10},
		{`-a`, []string{`-`, `a`}, 0},
		{`(-a)`, []string{`(`, `-`, `a`, `)`}, 0},
		{`a=-b`, []string{`a`, `=`, `-`, `b`}, 10},
		{`f(x,y)`, []string{`f`, `(`, `x`, `,`, `y`, `)`}, 3},
		{`a+-b`, []string{`a`, `+`, `-`, `b`}, 8},
		{`a\,b`, []string{`a`, `\,`, `b`}, 0},
		{`a+\,b`, []string{`a`, `+`, `\,`, `b`}, 8},
		{`a\quad=\quad b`, []string{`a`, `\quad`, `=`, `\quad`, `b`}, 10},
		{`{a+b}=c`, []string{`{a+b}`, `=`, `c`}, 10},
	} {
		if got := interAtomMu(t, r, c.tex, c.parts...); gomath.Abs(got-c.mu) > 1e-9 {
			t.Errorf("%s: %g mu of inter-atom space, want %g", c.tex, got, c.mu)
		}
	}
}

// `\,++x` is as wide whichever + is demoted: only the positions tell.
func TestTheFirstOperatorAfterASpaceIsTheUnaryOne(t *testing.T) {
	got, _, err := newRenderer(t).RenderSVGMetrics(`\,++x`, 18)
	if err != nil {
		t.Fatal(err)
	}
	// The first + straight after the 3mu space, then 4mu on each side of the
	// second one.
	for _, at := range []string{`translate(3,0)`, `translate(19.96,0)`, `translate(36.92,0)`} {
		if !strings.Contains(got, at) {
			t.Errorf("no %s in %s", at, got)
		}
	}
}

func TestClassesOfEveryOrderedPair(t *testing.T) {
	type pair = [2]atomClass
	// Between two ordinary atoms, these are the only pairs TeX rewrites.
	rewritten := map[pair]pair{
		{clsOp, clsBin}:    {clsOp, clsOrd},
		{clsBin, clsBin}:   {clsBin, clsOrd},
		{clsRel, clsBin}:   {clsRel, clsOrd},
		{clsOpen, clsBin}:  {clsOpen, clsOrd},
		{clsPunct, clsBin}: {clsPunct, clsOrd},
		{clsBin, clsRel}:   {clsOrd, clsRel},
		{clsBin, clsClose}: {clsOrd, clsClose},
		{clsBin, clsPunct}: {clsOrd, clsPunct},
	}
	list := func(spaced bool, cls ...atomClass) []*box {
		var items []*box
		space := func() {
			if spaced {
				items = append(items, &box{space: spaceRigid})
			}
		}
		space()
		for _, c := range cls {
			items = append(items, newBox(c))
			space()
		}
		return items
	}
	classes := func(items []*box) []atomClass {
		texClasses(items)
		var got []atomClass
		for _, it := range items {
			if it.space == spaceNone {
				got = append(got, it.cls)
			} else if it.cls != clsOrd {
				t.Errorf("a space was given class %d", it.cls)
			}
		}
		return got
	}
	for l := clsOrd; l <= clsInner; l++ {
		for r := clsOrd; r <= clsInner; r++ {
			inside, ok := rewritten[pair{l, r}]
			if !ok {
				inside = pair{l, r}
			}
			// Alone in a list, neither atom has both operands: any Bin goes.
			alone := pair{l, r}
			for i, c := range alone {
				if c == clsBin {
					alone[i] = clsOrd
				}
			}
			for _, spaced := range []bool{false, true} {
				want := []atomClass{clsOrd, inside[0], inside[1], clsOrd}
				if got := classes(list(spaced, clsOrd, l, r, clsOrd)); !slices.Equal(got, want) {
					t.Errorf("a %d %d b, spaced %v: %v, want %v", l, r, spaced, got, want)
				}
				if got := classes(list(spaced, l, r)); !slices.Equal(got, alone[:]) {
					t.Errorf("%d %d, spaced %v: %v, want %v", l, r, spaced, got, alone)
				}
			}
		}
	}
	if got := classes(list(true)); got != nil {
		t.Errorf("a list of one space has atoms: %v", got)
	}
}

// amsmath sets every second column of aligned and split as {{}##}. The values
// are pdflatex's, less the interword lengths (\quad and the like) in the parts;
// those with \, include its 3mu.
func TestTheEmptyAtomOpeningASecondColumn(t *testing.T) {
	r := newRenderer(t)
	for _, env := range []string{"aligned", "split"} {
		for _, c := range []struct {
			body  string
			parts []string
			mu    float64
		}{
			{`a&=b\\&\quad+c`, []string{`a`, `\quad`, `+`, `c`}, 8},
			{`a&=b\\&\qquad-c`, []string{`a`, `\qquad`, `-`, `c`}, 8},
			{`a&=b\\&\mskip18mu+c`, []string{`a`, `\mskip18mu`, `+`, `c`}, 8},
			{`a&=b\\&\quad=c`, []string{`a`, `\quad`, `=`, `c`}, 10},
			{`a&=b\\&\quad{}+c`, []string{`a`, `\quad`, `+`, `c`}, 8},
			{`a&\,+c`, []string{`a`, `+`, `c`}, 11},
			{`&\,=c`, []string{`=`, `c`}, 13},
			{`a&=b`, []string{`a`, `=`, `b`}, 10},
			{`a&+b`, []string{`a`, `+`, `b`}, 8},
			{`&+c`, []string{`+`, `c`}, 8},
			{`+c`, []string{`+`, `c`}, 0},
			{`a&b`, []string{`a`, `b`}, 0},
		} {
			tex := `\begin{` + env + `}` + c.body + `\end{` + env + `}`
			if got := interAtomMu(t, r, tex, c.parts...); gomath.Abs(got-c.mu) > 1e-9 {
				t.Errorf("%s: %g mu, want %g", tex, got, c.mu)
			}
		}
	}
	// No other environment has the {}: a + opening a cell stays unary.
	for _, c := range []struct{ tex, bare string }{
		{`\begin{gathered}+c\end{gathered}`, `c`},
		{`\begin{matrix}a&+c\end{matrix}`, `\begin{matrix}a&c\end{matrix}`},
		{`\begin{cases}a&+c\end{cases}`, `\begin{cases}a&c\end{cases}`},
		{`\begin{array}{cc}a&+c\end{array}`, `\begin{array}{cc}a&c\end{array}`},
	} {
		if got := interAtomMu(t, r, c.tex, c.bare, `+`); gomath.Abs(got) > 1e-9 {
			t.Errorf("%s: %g mu, want 0", c.tex, got)
		}
	}
}
