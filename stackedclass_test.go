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
		if got := binrelClass(c.items); got != c.want {
			t.Errorf("%s: class %d, want %d", c.name, got, c.want)
		}
	}
}
