package dot

import (
	"testing"
)

func TestMermaidSimple(t *testing.T) {
	di := NewGraph(Directed)
	n1 := di.Node("e1").Label("E1")
	n2 := di.Node("e2").Attr("shape", MermaidShapeRound).Attr("style", "fill:#90EE90")
	n1.Edge(n2, "what").Attr("x", "y")
	out := flatten(MermaidGraph(di, MermaidTopDown))
	if got, want := out, `graph TD;n1("E1");n2("e2");style n2 fill:#90EE90n1 -->|"what"| n2;`; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
}

func TestEmptyFlow(t *testing.T) {
	di := NewGraph(Directed)
	s := MermaidFlowchart(di, MermaidTopDown)
	if got, want := s, "flowchart TD;\n"; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
}
func TestEmptyGraphLR(t *testing.T) {
	di := NewGraph(Directed)
	s := MermaidGraph(di, MermaidLeftToRight)
	if got, want := s, "graph LR;\n"; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
	s = MermaidGraph(di, MermaidRightToLeft)
	if got, want := s, "graph RL;\n"; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
	s = MermaidGraph(di, MermaidBottomToTop)
	if got, want := s, "graph BT;\n"; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
	s = MermaidGraph(di, 42)
	if got, want := s, "graph TD;\n"; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
}
func TestMermaidShapes(t *testing.T) {
	di := NewGraph(Directed)
	di.Node("round").Attr("shape", MermaidShapeRound)
	di.Node("asym").Attr("shape", MermaidShapeAsymmetric)
	di.Node("circ").Attr("shape", MermaidShapeCircle)
	di.Node("cyl").Attr("shape", MermaidShapeCylinder)
	di.Node("rhom").Attr("shape", MermaidShapeRhombus)
	di.Node("stad").Attr("shape", MermaidShapeStadium)
	di.Node("sub").Attr("shape", MermaidShapeSubroutine)
	di.Node("trap").Attr("shape", MermaidShapeTrapezoid)
	di.Node("trapalt").Attr("shape", MermaidShapeTrapezoidAlt)
	s := MermaidGraph(di, MermaidLeftToRight)
	// t.Log(s)
	if got, want := flatten(s), `graph LR;n2>"asym"];n3(("circ"));n4[("cyl")];n5{"rhom"};n1("round");n6(["stad"]);n7[["sub"]];n8[/"trap"\];n9[\"trapalt"/];`; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
}

// Deprecated: Use MermaidShapeCircle instead of MermaidShapeCirle
func TestMermaidShapeCirle(t *testing.T) {
	di := NewGraph(Directed)
	di.Node("circ").Attr("shape", MermaidShapeCirle)
	s := MermaidGraph(di, MermaidLeftToRight)
	// t.Log(s)
	if got, want := flatten(s), `graph LR;n1(("circ"));`; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
}

func TestUndirectedMermaid(t *testing.T) {
	un := NewGraph(Undirected)
	un.Node("love").Edge(un.Node("happinez"))
	s := MermaidFlowchart(un, MermaidLeftToRight)
	//t.Log(s)
	if got, want := flatten(s), `flowchart LR;n2("happinez");n1("love");n1 --- n2;`; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
}

func TestNonStringLinkEdge(t *testing.T) {
	un := NewGraph(Undirected)
	un.Node("love").Edge(un.Node("happinez")).Attr("link", "---")
	s := MermaidFlowchart(un, MermaidLeftToRight)
	//t.Log(s)
	if got, want := flatten(s), `flowchart LR;n2("happinez");n1("love");n1 --- n2;`; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
}

func TestNonStringLabelEdge(t *testing.T) {
	un := NewGraph(Undirected)
	un.Node("love").Edge(un.Node("happinez")).Attr("label", true)
	s := MermaidFlowchart(un, MermaidLeftToRight)
	//t.Log(s)
	if got, want := flatten(s), `flowchart LR;n2("happinez");n1("love");n1 ---|"true"| n2;`; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
}

// example from https://mermaid.js.org/syntax/flowchart.html
// note that c1 and a2 are nodes created in their subgraphs to make the diagram match with the example.
func TestMermaidSubgraph(t *testing.T) {
	di := NewGraph(Directed)
	sub1 := di.Subgraph("one")
	sub1.Node("a1").Edge(sub1.Node("a2"))
	sub2 := di.Subgraph("two")
	sub2.Node("b1").Edge(sub2.Node("b2"))
	sub3 := di.Subgraph("THREE").Label("three")
	sub3.Node("c1").Edge(sub3.Node("c2"))

	sub3.Node("c1").Edge(sub1.Node("a2"))
	mf := MermaidFlowchart(di, MermaidLeftToRight)
	if got, want := flatten(mf), `flowchart LR;n8 --> n3;subgraph THREE [three];n8("c1");n9("c2");n8 --> n9;end;subgraph one [one];n2("a1");n3("a2");n2 --> n3;end;subgraph two [two];n5("b1");n6("b2");n5 --> n6;end;`; got != want {
		t.Errorf("got [%[1]v:%[1]T] want [%[2]v:%[2]T]", got, want)
	}
}

func TestUndirectedMermaidSubgraph(t *testing.T) {
	un := NewGraph(Undirected)
	sub := un.Subgraph("one")
	sub.Node("a").Edge(sub.Node("b"))
	mf := MermaidFlowchart(un, MermaidLeftToRight)
	if got, want := flatten(mf), `flowchart LR;subgraph one [one];n2("a");n3("b");n2 --- n3;end;`; got != want {
		t.Errorf("got [%[1]v:%[1]T] want [%[2]v:%[2]T]", got, want)
	}
}

// Mermaid numbers links across the whole diagram, so the edge in the subgraph is link 1.
func TestMermaidSubgraphLinkStyle(t *testing.T) {
	di := NewGraph(Directed)
	di.Edge(di.Node("a"), di.Node("b")).Attr("linkStyle", "stroke:red")
	sub := di.Subgraph("one")
	sub.Edge(sub.Node("c"), sub.Node("d")).Attr("linkStyle", "stroke:blue")
	mf := MermaidFlowchart(di, MermaidTopDown)
	if got, want := flatten(mf), `flowchart TD;n1("a");n2("b");n1 --> n2;linkStyle 0 stroke:redsubgraph one [one];n4("c");n5("d");n4 --> n5;linkStyle 1 stroke:blueend;`; got != want {
		t.Errorf("got [%[1]v:%[1]T] want [%[2]v:%[2]T]", got, want)
	}
}

// Edge ids must be unique in the whole diagram, also when edges are in subgraphs.
func TestMermaidSubgraphAnimate(t *testing.T) {
	di := NewGraph(Directed)
	di.Edge(di.Node("a"), di.Node("b")).Attr("animate", "true")
	sub := di.Subgraph("one")
	sub.Edge(sub.Node("c"), sub.Node("d")).Attr("animate", "true")
	mf := MermaidFlowchart(di, MermaidTopDown)
	if got, want := flatten(mf), `flowchart TD;n1("a");n2("b");n1 e0@--> n2;e0@{animate: true}subgraph one [one];n4("c");n5("d");n4 e1@--> n5;e1@{animate: true}end;`; got != want {
		t.Errorf("got [%[1]v:%[1]T] want [%[2]v:%[2]T]", got, want)
	}
}

// Nested subgraphs are written too, with their graph id because "in" is used twice here.
func TestMermaidNestedSubgraphs(t *testing.T) {
	di := NewGraph(Directed)
	one := di.Subgraph("one")
	in := one.Subgraph("in")
	deep := in.Subgraph("deep")
	otherIn := di.Subgraph("two").Subgraph("in")
	a, b := one.Node("a"), in.Node("b")
	c, d := deep.Node("c"), deep.Node("d")
	e := otherIn.Node("e")
	c.Edge(d).Attr("linkStyle", "stroke:red")
	a.Edge(c)
	b.Edge(e)
	mf := MermaidFlowchart(di, MermaidTopDown)
	if got, want := flatten(mf), `flowchart TD;n6 --> n8;n7 --> n10;subgraph one [one];n6("a");subgraph s2 [in];n7("b");subgraph s3 [deep];n8("c");n9("d");n8 --> n9;linkStyle 2 stroke:redend;end;end;subgraph two [two];subgraph s5 [in];n10("e");end;end;`; got != want {
		t.Errorf("got [%[1]v:%[1]T] want [%[2]v:%[2]T]", got, want)
	}
}

func TestMermaidFromBoxShape(t *testing.T) {
	graph := NewGraph(Directed)
	graph.Node("A").Box()
	graph.Edge(graph.Node("A"), graph.Node("B"))

	if got, want := flatten(MermaidGraph(graph, MermaidTopDown)), `graph TD;n1("A");n2("B");n1 --> n2;`; got != want {
		t.Errorf("got [%[1]v:%[1]T] want [%[2]v:%[2]T]", got, want)
	}
}

func TestMermaidRhombusFromString(t *testing.T) {
	di := NewGraph(Directed)
	di.Node("r").Attr("shape", "rhombus")
	if got, want := flatten(MermaidFlowchart(di, MermaidTopDown)), `flowchart TD;n1{"r"};`; got != want {
		t.Errorf("got [%[1]v:%[1]T] want [%[2]v:%[2]T]", got, want)
	}
}

func TestLookupShape(t *testing.T) {
	tests := []struct {
		name      string
		shapeName string
		wantShape shape
		wantOk    bool
	}{
		{"round", "round", MermaidShapeRound, true},
		{"box", "box", MermaidShapeRound, true},
		{"asymmetric", "asymmetric", MermaidShapeAsymmetric, true},
		{"circle", "circle", MermaidShapeCircle, true},
		{"cylinder", "cylinder", MermaidShapeCylinder, true},
		{"rhombus", "rhombus", MermaidShapeRhombus, true},
		{"rhombux", "rhombux", MermaidShapeRhombus, true},
		{"stadium", "stadium", MermaidShapeStadium, true},
		{"subroutine", "subroutine", MermaidShapeSubroutine, true},
		{"trapezoid", "trapezoid", MermaidShapeTrapezoid, true},
		{"trapezoid-alt", "trapezoid-alt", MermaidShapeTrapezoidAlt, true},
		{"hexagon", "hexagon", MermaidShapeHexagon, true},
		{"parallelogram", "parallelogram", MermaidShapeParallelogram, true},
		{"parallelogram-alt", "parallelogram-alt", MermaidShapeParallelogramAlt, true},
		{"unknown", "unknown", shape{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotShape, gotOk := lookupShape(tt.shapeName)
			if gotShape != tt.wantShape || gotOk != tt.wantOk {
				t.Errorf("lookupShape(%q) = (%v, %v), want (%v, %v)", tt.shapeName, gotShape, gotOk, tt.wantShape, tt.wantOk)
			}
		})
	}
}

func TestMermaidAnimatedLinkStyleEdge(t *testing.T) {
	graph := NewGraph(Directed)
	graph.Node("A").Box()
	graph.Edge(graph.Node("A"), graph.Node("B")).Apply(func(e Edge) {
		e.Attr("linkStyle", "stroke:red").Attr("animate", "true")
	})

	if got, want := flatten(MermaidGraph(graph, MermaidTopDown)), `graph TD;n1("A");n2("B");n1 e0@--> n2;linkStyle 0 stroke:rede0@{animate: true}`; got != want {
		t.Errorf("got [%[1]v:%[1]T] want [%[2]v:%[2]T]", got, want)
	}
}

// Like a non-string label, a non-string animate value should not panic.
func TestMermaidNonStringAnimate(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("panic: %v", r)
		}
	}()
	di := NewGraph(Directed)
	di.Edge(di.Node("a"), di.Node("b")).Attr("animate", true)
	if got, want := flatten(MermaidFlowchart(di, MermaidTopDown)), `flowchart TD;n1("a");n2("b");n1 e0@--> n2;e0@{animate: true}`; got != want {
		t.Errorf("got [%[1]v:%[1]T] want [%[2]v:%[2]T]", got, want)
	}
}

// Like a non-string label, a non-string node style should not panic.
func TestMermaidNonStringNodeStyle(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("panic: %v", r)
		}
	}()
	di := NewGraph(Directed)
	di.Node("a").Attr("style", 42)
	if got, want := flatten(MermaidFlowchart(di, MermaidTopDown)), `flowchart TD;n1("a");style n1 42`; got != want {
		t.Errorf("got [%[1]v:%[1]T] want [%[2]v:%[2]T]", got, want)
	}
}
