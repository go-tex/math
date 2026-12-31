package math

import (
	gomath "math"
	"testing"
)

func al(s string) string { return `\begin{aligned}` + s + `\end{aligned}` }

// The expected values are what pdfTeX 1.40.26 with amsmath sets, less the
// trailing 10pt tabskip of a one-row aligned and the 16.2 px this engine puts
// between two column pairs.
func TestStackedDotsAndNestedAlignedSpacing(t *testing.T) {
	r := newRenderer(t)
	const pair = 16.2 // 0.9em at 18px
	for _, c := range []struct {
		tex   string
		parts []string
		mu    float64
	}{
		{`a\overset{x}{b}c`, []string{"a", "b", "c"}, 0},
		{`a\overset{x}{=}b`, []string{"a", "=", "b"}, 10},
		{`a\underset{x}{=}b`, []string{"a", "=", "b"}, 10},
		{`a\overset{x}=b`, []string{"a", "=", "b"}, 10},
		{`a\overset{x}{+}b`, []string{"a", "+", "b"}, 8},
		{`a\overset{x}+b`, []string{"a", "+", "b"}, 8},
		{`a\overset{x}{{=}}b`, []string{"a", "=", "b"}, 0},
		{`a\overset{x}{a=b}c`, []string{"a", "a", "=", "b", "c"}, 10},
		{`a\overset{x}{+b}c`, []string{"a", "+", "b", "c"}, 8},
		{`a\overset{x}{=+}b`, []string{"a", "=", "+", "b"}, 15},
		{al(`a&\overset{x}{=}b`), []string{"a", "=", "b"}, 10},
		{al(`a&\cdots b`), []string{"a", `\cdots`, "b"}, 6},
		{al(`a&\ldots b`), []string{"a", `\ldots`, "b"}, 6},
		{al(`a&\dots b`), []string{"a", `\dots`, "b"}, 6},
		{`a\cdots b`, []string{"a", `\cdots`, "b"}, 6},
		{`a\ddots b`, []string{"a", `\ddots`, "b"}, 6},
		{`a\mathellipsis b`, []string{"a", `\ldots`, "b"}, 6},
		{`a\vdots b`, []string{"a", `\vdots`, "b"}, 0},
		{al(`u&` + al(`a&=b`)), []string{"u", "a", "=", "b"}, 10},
		{`a` + al(`b`) + `c`, []string{"a", "b", "c"}, 0},
		{`a\begin{gathered}b\end{gathered}c`, []string{"a", "b", "c"}, 0},
		// Two column pairs: each second column opens with {}.
		{al(`a&=b&c&=d`), []string{"a", "=", "b", "c", "=", "d"}, 20 + pair},
		{al(`a&=b&c&+d`), []string{"a", "=", "b", "c", "+", "d"}, 18 + pair},
	} {
		if got := interAtomMu(t, r, c.tex, c.parts...); gomath.Abs(got-c.mu) > 1e-9 {
			t.Errorf("%s: %.4f mu, want %g", c.tex, got, c.mu)
		}
	}
}

// The values are what pdfTeX sets between a formula with its muskips and the
// same one with them zeroed, outside the parts given.
func TestBoxedScriptTextAndLongRunClasses(t *testing.T) {
	r := newRenderer(t)
	const (
		box2cdots = `\scalebox{2}{$\cdots$}`
		box2over  = `\scalebox{2}{$\overset{x}{=}$}`
		box2eq    = `\scalebox{2}{$=$}`
		mirror    = `\reflectbox{$\cdots$}`
	)
	for _, c := range []struct {
		tex   string
		parts []string
		mu    float64
	}{
		// A box is Ord, whatever is in it.
		{`a` + box2cdots + `b`, []string{"a", box2cdots, "b"}, 0},
		{`a` + box2over + `b`, []string{"a", box2over, "b"}, 0},
		{`a\overset{}{` + box2eq + `}b`, []string{"a", box2eq, "b"}, 0},
		{`a` + box2eq + `b`, []string{"a", box2eq, "b"}, 0},
		{`a` + mirror + `b`, []string{"a", mirror, "b"}, 0},
		// \binrel@ over a run of binary operators. What is left is the glue
		// inside the base, and outside it only for a relation.
		{`a\overset{}{++a}c`, []string{"a", "+", "+", "a", "c"}, 8},
		{`a\overset{x}{++y}b`, []string{"a", "+", "+", "y", "b"}, 8},
		{`a\underset{x}{--a}b`, []string{"a", "-", "-", "a", "b"}, 8},
		{`a\overset{}{--a}b`, []string{"a", "-", "-", "a", "b"}, 8},
		{`a\overset{}{++(}b`, []string{"a", "+", "+", "(", "b"}, 8},
		{`a\overset{}{++\mathop{b}}c`, []string{"a", "+", "+", `\mathop{b}`, "c"}, 8},
		{`a\overset{}{++\mathellipsis}c`, []string{"a", "+", "+", `\ldots`, "c"}, 8},
		{`a\overset{}{++a=}c`, []string{"a", "+", "+", "a", "=", "c"}, 23},
		{`a\overset{}{+++=}c`, []string{"a", "+", "+", "+", "=", "c"}, 23},
		{`a\overset{}{++(=}c`, []string{"a", "+", "+", "(", "=", "c"}, 18},
		{`a\overset{x}{b++}c`, []string{"a", "b", "+", "+", "c"}, 8},
		{`a\overset{x}{=a+)}c`, []string{"a", "=", "a", "+", ")", "c"}, 15},
		{`a\overset{x}{=)}c`, []string{"a", "=", ")", "c"}, 10},
		{`a\overset{x}{+a=}c`, []string{"a", "+", "a", "=", "c"}, 13},
		{`a\overset{x}\cdots b`, []string{"a", `\cdots`, "b"}, 0},
		// In script style a base has no medium or thick space to be measured.
		{`a\overset{}{\scriptstyle =}b`, []string{"a", `\scriptstyle =`, "b"}, 0},
		{`a\overset{}{\scriptstyle +}b`, []string{"a", `\scriptstyle +`, "b"}, 0},
		{`a\overset{}{\scriptstyle a=}b`, []string{"a", `\scriptstyle a`, `\scriptstyle =`, "b"}, 0},
		{`a\overset{}{=\scriptstyle a}b`, []string{"a", "=", `\scriptstyle a`, "b"}, 10},
		{`a\overset{}{+\scriptstyle a}b`, []string{"a", "+", `\scriptstyle a`, "b"}, 8},
		// \binrel@ measures in text style, so a script around it changes nothing.
		{`a\overset{}{\scriptstyle a\displaystyle +}b`, []string{"a", `{\scriptstyle a\displaystyle +}`, "b"}, 8},
		// The dots of text mode are not a \mathinner; those of its maths are.
		{`a\text{on\ldots}b`, []string{"a", `\text{on\ldots}`, "b"}, 0},
		{`a\text{on\dots}b`, []string{"a", `\text{on\dots}`, "b"}, 0},
		{`a\mbox{on\ldots}b`, []string{"a", `\mbox{on\ldots}`, "b"}, 0},
		{`a\text{$\ldots$}b`, []string{"a", `\ldots`, "b"}, 0},
		{`\text{on $a\ldots b$ x}`, []string{`\text{on }`, "a", `\ldots`, "b", `\text{ x}`}, 6},
	} {
		if got := interAtomMu(t, r, c.tex, c.parts...); gomath.Abs(got-c.mu) > 1e-9 {
			t.Errorf("%s: %.4f mu, want %g", c.tex, got, c.mu)
		}
	}
	// On its own \text{on\ldots} has no space before the dots.
	if got := interAtomMu(t, r, `\text{on\ldots}`, `\text{on}`, `\ldots`); gomath.Abs(got) > 1e-9 {
		t.Errorf(`\text{on\ldots}: %.4f mu before the dots, want 0`, got)
	}
}

// matrix keeps the class it had: Inner here, although TeX makes it an Ord.
func TestMatrixKeepsItsClass(t *testing.T) {
	r := newRenderer(t)
	m := `\begin{matrix}b\end{matrix}`
	if got := interAtomMu(t, r, `a`+m+`c`, "a", m, "c"); gomath.Abs(got-6) > 1e-9 {
		t.Errorf("%.4f mu around a matrix, want 6", got)
	}
}

func TestAlignedLevels(t *testing.T) {
	r := newRenderer(t)
	width := func(tex string) float64 {
		_, m, err := r.RenderSVGMetrics(tex, 18)
		if err != nil {
			t.Fatalf("render(%q): %v", tex, err)
		}
		return m.Width
	}
	// Its cells are at level 0 even inside a script, so \mathchoice takes the
	// same branch there.
	choice := al(`\mathchoice{a}{b}{cccc}{ddddd}`)
	space := width(`1_{{}}`) - width(`1`)
	if got, want := width(`1_{`+choice+`}`), width(`1`)+width(choice)+space; gomath.Abs(got-want) > 1e-9 {
		t.Errorf("aligned in a script: %.4f wide, want %.4f", got, want)
	}
	// In a fraction in text style the cells are at the text size too, as in TeX.
	for _, env := range []string{
		al(`a&=b`),
		`\begin{split}a&=b\end{split}`,
		`\begin{gathered}a=b\end{gathered}`,
	} {
		got, want := width(`\frac{`+env+`}{c}`), width(`\dfrac{`+env+`}{c}`)
		if gomath.Abs(got-want) > 1e-9 {
			t.Errorf("%s in a text-style fraction: %.4f wide, want %.4f", env, got, want)
		}
	}
	// smallmatrix is not a script level, so aligned in it stays small, as before
	// (TeX sets it full size).
	small := width(`\begin{smallmatrix}` + al(`a&=b`) + `\end{smallmatrix}`)
	if full := width(al(`a&=b`)); small >= full {
		t.Errorf("aligned in smallmatrix: %.4f wide, not below %.4f", small, full)
	}
}

// Inside a script the cells are still set at the text size and spaced, so the
// environment takes the room it takes alone.
func TestAlignedInAScriptIsSetAtTextSize(t *testing.T) {
	r := newRenderer(t)
	width := func(tex string) float64 {
		_, m, err := r.RenderSVGMetrics(tex, 18)
		if err != nil {
			t.Fatalf("render(%q): %v", tex, err)
		}
		return m.Width
	}
	space := width(`1_{{}}`) - width(`1`)
	for _, env := range []string{
		al(`a&=b`),
		`\begin{gathered}a=b\end{gathered}`,
	} {
		for _, script := range []string{`_`, `^`} {
			tex := `1` + script + `{` + env + `}`
			if got, want := width(tex), width(`1`)+width(env)+space; gomath.Abs(got-want) > 1e-9 {
				t.Errorf("%s: %.4f wide, want %.4f", tex, got, want)
			}
		}
	}
	// A matrix keeps the script size.
	m := `\begin{matrix}a=b\end{matrix}`
	if width(`1_{`+m+`}`) >= width(`1`)+width(m) {
		t.Errorf("a matrix in a script is no longer set small")
	}
}

func TestBinrelClass(t *testing.T) {
	atoms := func(cs ...atomClass) []*box {
		var items []*box
		for _, c := range cs {
			items = append(items, newBox(c))
		}
		return items
	}
	space := &box{space: spaceRigid}
	for _, c := range []struct {
		name  string
		items []*box
		want  atomClass
	}{
		{"empty", nil, clsOrd},
		{"ord", atoms(clsOrd), clsOrd},
		{"rel", atoms(clsRel), clsRel},
		{"bin", atoms(clsBin), clsBin},
		{"spaces around a rel", []*box{space, newBox(clsRel), space}, clsRel},
		{"rel first", atoms(clsRel, clsOrd), clsRel},
		{"rel last", atoms(clsOrd, clsRel), clsRel},
		{"bin first", atoms(clsBin, clsOrd), clsBin},
		{"bin last", atoms(clsOrd, clsBin), clsBin},
		{"bin before rel", atoms(clsBin, clsRel), clsRel},
		{"bin before close", atoms(clsBin, clsClose), clsOrd},
		{"bin before punct", atoms(clsBin, clsPunct), clsOrd},
		{"two bins", atoms(clsBin, clsBin), clsBin},
		{"bin after rel", atoms(clsRel, clsBin), clsRel},
		{"bin after op", atoms(clsOp, clsBin), clsOrd},
		{"bin after open", atoms(clsOpen, clsBin), clsOrd},
		{"bin after punct", atoms(clsPunct, clsBin), clsOrd},
		{"later bin before rel", atoms(clsRel, clsBin, clsRel), clsRel},
	} {
		if got := binrelClass(c.items, false); got != c.want {
			t.Errorf("%s: class %d, want %d", c.name, got, c.want)
		}
	}
}
