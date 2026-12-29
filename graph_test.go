package dot

import (
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestEmpty(t *testing.T) {
	di := NewGraph(Directed)
	if got, want := flatten(di.String()), `digraph  {}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestEmptyStrictDirected(t *testing.T) {
	di := NewGraph(Directed, Strict)
	if got, want := flatten(di.String()), `strict digraph  {}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
	di2 := NewGraph(Strict, Directed)
	if got, want := flatten(di2.String()), `strict digraph  {}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}

}

func TestOverrideID(t *testing.T) {
	caught := false
	defer func() {
		if r := recover(); r != nil {
			caught = true
		}
	}()
	di := NewGraph(Directed)
	di.ID("one")
	if got, want := di.GetID(), "one"; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
	di.ID("two")
	if !caught {
		t.Fail()
	}
}

func TestEmptyWithIDAndAttributes(t *testing.T) {
	di := NewGraph(Directed)
	di.ID("test")
	di.Attr("style", "filled")
	di.Attr("color", "lightgrey")
	if got, want := flatten(di.String()), `digraph test {color="lightgrey";style="filled";}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestEmptyWithHTMLLabel(t *testing.T) {
	di := NewGraph(Directed)
	di.ID("test")
	di.Attr("label", HTML("<B>Hi</B>"))
	if got, want := flatten(di.String()), `digraph test {label=<<B>Hi</B>>;}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestDeleteNode(t *testing.T) {
	di := NewGraph(Undirected)
	n1 := di.Node("A")
	n2 := di.Node("B")
	n3 := di.Node("C")
	di.Edge(n1, n2) // Will be deleted
	di.Edge(n2, n3) // Will also be deleted
	di.Edge(n1, n3) // Must not be deleted
	wasDeleted := di.DeleteNode("B")
	if got, want := flatten(di.String()), `graph  {n1[label="A"];n3[label="C"];n1--n3;}`; wasDeleted && got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestDeleteNodeWithParallelEdges(t *testing.T) {
	di := NewGraph(Directed)
	a, b, c := di.Node("A"), di.Node("B"), di.Node("C")
	di.Edge(a, b, "one")
	di.Edge(a, b, "two")
	di.Edge(a, c)
	if !di.DeleteNode("B") {
		t.Error("expected node B to be deleted")
	}
	if got, want := flatten(di.String()), `digraph  {n1[label="A"];n3[label="C"];n1->n3;}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestDeleteNodeWithReferencesInOtherGraphs(t *testing.T) {
	build := func() (root, sub *Graph) {
		root = NewGraph(Directed)
		a, b := root.Node("A"), root.Node("B")
		sub = root.Subgraph("sub")
		c, d := sub.Node("C"), sub.Node("D")
		root.Edge(a, b)
		root.Edge(a, c)
		root.Edge(c, b)
		sub.Edge(c, d)
		root.AddToSameRank("one", a, c)
		root.AddToSameRank("two", c)
		return
	}
	for _, tt := range []struct {
		name, id, want string
	}{
		{"edges in root, node in subgraph", "C",
			`digraph  {subgraph s3 {label="sub";n5[label="D"];}n1[label="A"];n2[label="B"];n1->n2;{rank=same; n1;};}`},
		{"node in parent", "B",
			`digraph  {subgraph s3 {label="sub";n4[label="C"];n5[label="D"];n4->n5;}n1[label="A"];n1->n4;`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root, sub := build()
			if !sub.DeleteNode(tt.id) {
				t.Errorf("expected node %s to be deleted", tt.id)
			}
			if root.HasNodeWithID(tt.id) || sub.HasNodeWithID(tt.id) {
				t.Errorf("node %s still exists", tt.id)
			}
			// the order of ranks is not fixed
			if got := flatten(root.String()); !strings.HasPrefix(got, tt.want) {
				t.Errorf("got [%v] want [%v]", got, tt.want)
			}
		})
	}
}

func TestDeleteNodeKeepsNodeWithSameID(t *testing.T) {
	root := NewGraph(Directed)
	one, two := root.Subgraph("one"), root.Subgraph("two")
	x := root.Node("X")
	root.Edge(one.Node("A"), x)
	root.Edge(two.Node("A"), x)
	if !one.DeleteNode("A") {
		t.Error("expected node A of the first subgraph to be deleted")
	}
	want := `digraph  {subgraph s1 {label="one";}subgraph s2 {label="two";n5[label="A"];}n3[label="X"];n5->n3;}`
	if got := flatten(root.String()); got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestDeleteNodeInCopyOfSubgraph(t *testing.T) {
	root := NewGraph(Directed)
	sub := root.Subgraph("sub")
	a, b := sub.Node("A"), sub.Node("B")
	sub.Edge(a, b)
	root.Edge(root.Node("C"), b)
	before := root.String()
	clone := sub.DeepCopy()
	if !clone.DeleteNode("B") {
		t.Error("expected node B to be deleted")
	}
	if got, want := flatten(clone.String()), `subgraph s1 {label="sub";n2[label="A"];}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
	if got := root.String(); got != before {
		t.Errorf("original has changed, got [%v] want [%v]", got, before)
	}
}

func TestDeleteNodeWhenNodeDoesNotExist(t *testing.T) {
	di := NewGraph(Directed)
	n1 := di.Node("A")
	n2 := di.Node("B")
	n3 := di.Node("C")
	di.Edge(n1, n2)
	di.Edge(n2, n3)
	wasDeleted := di.DeleteNode("D")

	if got, want := flatten(di.String()), `digraph  {n1[label="A"];n2[label="B"];n3[label="C"];n1->n2;n2->n3;}`; !wasDeleted && got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestEmptyWithLiteralValueLabel(t *testing.T) {
	di := NewGraph(Directed)
	di.ID("test")
	di.Attr("label", Literal(`"left-justified text\l"`))
	if got, want := flatten(di.String()), `digraph test {label="left-justified text\l";}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestTwoConnectedNodes(t *testing.T) {
	di := NewGraph(Directed)
	n1 := di.Node("A")
	n2 := di.Node("B")
	if !di.HasNode(n1) {
		t.Fail()
	}
	di.Edge(n1, n2)
	if got, want := flatten(di.String()), `digraph  {n1[label="A"];n2[label="B"];n1->n2;}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestHasNodeWithID(t *testing.T) {
	g := NewGraph(Directed)
	g.Node("A")
	if !g.HasNodeWithID("A") {
		t.Error("expected to have node with id A")
	}
	if g.HasNodeWithID("B") {
		t.Error("not expected to have node with id B")
	}
}

func TestGraph_FindEdges(t *testing.T) {
	di := NewGraph(Directed)
	n1 := di.Node("A")
	n2 := di.Node("B")
	want := []Edge{di.Edge(n1, n2)}
	got := di.FindEdges(n1, n2)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TestGraph.FindEdges() = %v, want %v", got, want)
	}
	n3 := di.Node("C")
	n2.Edge(n3)
	list := want[0].EdgesTo(n3)
	if len(list) != 1 {
		t.Fail()
	}
}

func TestSubgraph(t *testing.T) {
	di := NewGraph(Directed)
	sub := di.Subgraph("test-id")
	if second := di.Subgraph("test-id"); second != sub {
		t.Fatal()
	}
	sub.Attr("style", "filled")
	if got, want := flatten(di.String()), `digraph  {subgraph s1 {label="test-id";style="filled";}}`; got != want {
		t.Errorf("got\n[%v] want\n[%v]", got, want)
	}
	sub.Label("new-label")
	if got, want := flatten(di.String()), `digraph  {subgraph s1 {label="new-label";style="filled";}}`; got != want {
		t.Errorf("got\n[%v] want\n[%v]", got, want)
	}
	found, _ := di.FindSubgraph("test-id")
	if got, want := found, sub; got != want {
		t.Errorf("got [%v:%T] want [%v:%T]", got, got, want, want)
	}
	subsub := sub.Subgraph("sub-test-id")
	found, _ = subsub.FindSubgraph("test-id")
	if got, want := found, sub; got != want {
		t.Errorf("got [%v:%T] want [%v:%T]", got, got, want, want)
	}
}

func TestSubgraphIgnoreStrict(t *testing.T) {
	di := NewGraph()
	_ = di.Subgraph("test", ClusterOption{}, Strict)
	if got, want := flatten(di.String()), `digraph  {subgraph cluster_s1 {label="test";}}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
	di2 := NewGraph()
	_ = di2.Subgraph("test", Strict, ClusterOption{})
	if got, want := flatten(di2.String()), `digraph  {subgraph cluster_s1 {label="test";}}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestSubgraphClusterOption(t *testing.T) {
	di := NewGraph(Directed)
	sub := di.Subgraph("test", ClusterOption{})
	if got, want := sub.id, "cluster_s1"; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

// Graphviz does not accept -> in an undirected graph, also not in its subgraphs.
func TestUndirectedSubgraph(t *testing.T) {
	un := NewGraph(Undirected)
	sub := un.Subgraph("one", ClusterOption{})
	sub.Node("a").Edge(sub.Node("b"))
	nested := sub.Subgraph("two")
	nested.Node("c").Edge(nested.Node("d"))
	if got, want := flatten(un.String()), `graph  {subgraph cluster_s1 {subgraph s4 {label="two";n5[label="c"];n6[label="d"];n5--n6;}label="one";n2[label="a"];n3[label="b"];n2--n3;}}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestEdgeLabel(t *testing.T) {
	di := NewGraph(Directed)
	n1 := di.Node("e1")
	n2 := di.Node("e2")
	n1.Edge(n2, "what").Attr("x", "y")
	if got, want := flatten(di.String()), `digraph  {n1[label="e1"];n2[label="e2"];n1->n2[label="what",x="y"];}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestSameRank(t *testing.T) {
	di := NewGraph(Directed)
	foo1 := di.Node("foo1")
	foo2 := di.Node("foo2")
	bar := di.Node("bar")
	foo1.Edge(foo2)
	foo1.Edge(bar)
	di.AddToSameRank("top-row", foo1, foo2)
	if got, want := flatten(di.String()), `digraph  {n3[label="bar"];n1[label="foo1"];n2[label="foo2"];n1->n2;n1->n3;{rank=same; n1;n2;};}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

// dot -Tpng cluster.dot > cluster.png && open cluster.png
func TestCluster(t *testing.T) {
	di := NewGraph(Directed)
	outside := di.Node("Outside")
	clusterA := di.Subgraph("Cluster A", ClusterOption{})
	insideOne := clusterA.Node("one")
	insideTwo := clusterA.Node("two")
	clusterB := di.Subgraph("Cluster B", ClusterOption{})
	insideThree := clusterB.Node("three")
	insideFour := clusterB.Node("four")
	outside.Edge(insideFour).Edge(insideOne).Edge(insideTwo).Edge(insideThree).Edge(outside)
	os.WriteFile("doc/cluster.dot", []byte(di.String()), os.ModePerm)

	count := 0
	di.WalkEdges(func(e Edge) bool {
		count++
		return true
	})
	if got, want := count, 5; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestAbortEdgesWalk(t *testing.T) {
	di := NewGraph(Directed)
	n1 := di.Node("A")
	n2 := di.Node("B")
	n3 := di.Node("C")
	di.Edge(n1, n2)
	di.Edge(n2, n3)

	cfound := false
	di.WalkEdges(func(e Edge) bool {
		if e.To().ID() == "C" {
			cfound = true
			return false
		}
		return true
	})
	if !cfound {
		t.Fail()
	}
}

// remove tabs and newlines and spaces
func flatten(s string) string {
	return strings.Replace((strings.Replace(s, "\n", "", -1)), "\t", "", -1)
}

func TestDeleteLabel(t *testing.T) {
	g := NewGraph()
	n := g.Node("my-id")
	n.AttributesMap.Delete("label")
	if got, want := flatten(g.String()), `digraph  {n1;}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestGraph_FindNodeById_emptyGraph(t *testing.T) {
	di := NewGraph(Directed)

	_, found := di.FindNodeById("F")

	if got, want := found, false; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestGraph_FindNodeById_multiNodeGraph(t *testing.T) {
	di := NewGraph(Directed)
	di.Node("A")
	di.Node("B")

	node, found := di.FindNodeById("A")

	if got, want := node.id, "A"; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}

	if got, want := found, true; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestGraph_FindNodeById_multiNodesInSubGraphs(t *testing.T) {
	di := NewGraph(Directed)
	di.Node("A")
	di.Node("B")
	sub := di.Subgraph("new subgraph")
	sub.Node("C")

	node, found := di.FindNodeById("C")

	if got, want := node.id, "C"; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}

	if got, want := found, true; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestGraph_FindNodes_multiNodesInSubGraphs(t *testing.T) {
	di := NewGraph(Directed)
	di.Node("A")
	di.Node("B")
	sub := di.Subgraph("new subgraph")
	sub.Node("C")

	nodes := di.FindNodes()

	if got, want := len(nodes), 3; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestLabelWithEscaping(t *testing.T) {
	di := NewGraph(Directed)
	n := di.Node("without linefeed")
	n.Attr("label", Literal(`"with \l linefeed"`))
	if got, want := flatten(di.String()), `digraph  {n1[label="with \l linefeed"];}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
}

func TestGraphNodeInitializer(t *testing.T) {
	di := NewGraph(Directed)
	di.NodeInitializer(func(n Node) {
		n.Attr("test", "test")
	})
	n := di.Node("A")
	if got, want := n.attributes["test"], "test"; got != want {
		t.Errorf("got [%v:%T] want [%v:%T]", got, got, want, want)
	}
}

func TestGraphEdgeInitializer(t *testing.T) {
	di := NewGraph(Directed)
	di.EdgeInitializer(func(e Edge) {
		e.Attr("test", "test")
	})
	e := di.Node("A").Edge(di.Node("B"))
	if got, want := e.attributes["test"], "test"; got != want {
		t.Errorf("got [%v:%T] want [%v:%T]", got, got, want, want)
	}
}

func TestGraphCreateNodeOnce(t *testing.T) {
	di := NewGraph(Undirected)
	n1 := di.Node("A")
	n2 := di.Node("A")
	if got, want := n1, n2; &n1 == &n2 {
		t.Errorf("got [%v:%T] want [%v:%T]", got, got, want, want)
	}
}

func TestGraphCommonParent(t *testing.T) {
	di := NewGraph(Directed)
	a := di.Node("a")
	b := di.Node("b")
	s1 := di.Subgraph("s1")
	a1 := s1.Node("a1")
	b1 := s1.Node("b1")
	s2 := di.Subgraph("s2")
	a2 := s2.Node("a2")
	b2 := s2.Node("b2")
	a.Edge(a1)
	b.Edge(b2)
	e := a2.Edge(b1)
	if got, want := flatten(di.String()), `digraph  {subgraph s3 {label="s1";n4[label="a1"];n5[label="b1"];}subgraph s6 {label="s2";n7[label="a2"];n8[label="b2"];}n1[label="a"];n2[label="b"];n1->n4;n7->n5;n2->n8;}`; got != want {
		t.Errorf("got [%v] want [%v]", got, want)
	}
	list := di.FindEdges(a2, b1)
	if len(list) != 1 {
		t.Fail()
	}
	if !reflect.DeepEqual(list[0], e) {
		t.Fail()
	}
	same := a2.EdgesTo(b1)
	if !reflect.DeepEqual(list, same) {
		t.Fail()
	}
}

func TestReverseEdge(t *testing.T) {
	di := NewGraph(Directed)
	if !di.IsDirected() {
		t.Fail()
	}
	a := di.Node("a")
	b := di.Node("b")
	e := a.ReverseEdge(b)
	if got, want := flatten(di.String()), `digraph  {n1[label="a"];n2[label="b"];n2->n1;}`; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
	if got, want := e.From().ID(), b.ID(); got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
	if got, want := e.To().id, a.id; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
	m := di.EdgesMap()
	if got, want := len(m), 1; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
	if got, want := len(m["b"]), 1; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
	c := di.Node("c")
	e.ReverseEdge(c)
	if got, want := flatten(di.String()), `digraph  {n1[label="a"];n2[label="b"];n3[label="c"];n2->n1;n3->n1;}`; got != want {
		t.Errorf("got [%v]:%T want [%v]:%T", got, got, want, want)
	}
}

func TestFindNodeWithLabel(t *testing.T) {
	di := NewGraph(Directed)
	di.Node("A")
	di.Node("B")
	sub := di.Subgraph("new subgraph")
	sub.Node("C")

	n1, ok := di.FindNodeWithLabel("B")
	if !ok {
		t.Fail()
	}
	if l := n1.GetAttr("label"); l != "B" {
		t.Fail()
	}

	n2, ok := sub.FindNodeWithLabel("A")
	if !ok {
		t.Fail()
	}
	if l := n2.GetAttr("label"); l != "A" {
		t.Fail()
	}

	_, ok = sub.FindNodeWithLabel("D")
	if ok {
		t.Fail()
	}
}

func TestNodeGetAttributesCopy(t *testing.T) {
	di := NewGraph(Directed)
	n := di.Node("A")
	n.Attr("foo", "bar")
	attrs := n.GetAttributes()
	attrs["foo"] = "bar"
	attrs2 := n.GetAttributes()
	if v, ok := attrs2["foo"]; !ok || v != "bar" {
		t.Errorf("expected foo=bar, got %v", attrs2)
	}
}

func TestDeepCopy(t *testing.T) {
	g := NewGraph(Directed)
	g.ID("original")
	g.Attr("color", "blue")

	n1 := g.Node("A").Attr("label", "Node A")
	n2 := g.Node("B").Attr("label", "Node B")
	n3 := g.Node("C").Attr("label", "Node C")

	e1 := g.Edge(n1, n2).Label("A to B")
	e1.Attr("weight", 2)

	sub := g.Subgraph("sub1")
	sub.Node("D").Attr("label", "Node D")

	g.AddToSameRank("top-row", n1, n2, n3)

	clone := g.DeepCopy()

	if clone.GetID() != g.GetID() {
		t.Errorf("Expected graph ID %v, got %v", g.GetID(), clone.GetID())
	}

	if clone.Value("color") != g.Value("color") {
		t.Errorf("Expected graph color %v, got %v", g.Value("color"), clone.Value("color"))
	}

	if len(clone.nodes) != len(g.nodes) {
		t.Errorf("Expected %d nodes, got %d", len(g.nodes), len(clone.nodes))
	}
	for id, originalNode := range g.nodes {
		copiedNode, exists := clone.nodes[id]
		if !exists {
			t.Errorf("Node %v missing in copied graph", id)
		}
		if copiedNode.Value("label") != originalNode.Value("label") {
			t.Errorf("Node %v: expected label %v, got %v", id, originalNode.Value("label"), copiedNode.Value("label"))
		}
	}

	if len(clone.edgesFrom) != len(g.edgesFrom) {
		t.Errorf("Expected %d edges, got %d", len(g.edgesFrom), len(clone.edgesFrom))
	}
	for from, edges := range g.edgesFrom {
		copiedEdges, exists := clone.edgesFrom[from]
		if !exists {
			t.Errorf("Edges from %v missing in copied graph", from)
		}
		for i, edge := range edges {
			if copiedEdges[i].Value("label") != edge.Value("label") {
				t.Errorf("Edge from %v: expected label %v, got %v", from, edge.Value("label"), copiedEdges[i].Value("label"))
			}
			if copiedEdges[i].Value("weight") != edge.Value("weight") {
				t.Errorf("Edge from %v: expected weight %v, got %v", from, edge.Value("weight"), copiedEdges[i].Value("weight"))
			}
		}
	}

	keys := make([]string, 0, len(g.subgraphs))
	for id := range g.subgraphs {
		keys = append(keys, id)
	}
	sort.Strings(keys)
	if len(clone.subgraphs) != len(g.subgraphs) {
		t.Errorf("Expected %d subgraphs, got %d", len(g.subgraphs), len(clone.subgraphs))
	}
	for _, id := range keys {
		originalSubgraph := g.subgraphs[id]
		copiedSubgraph, exists := clone.subgraphs[id]
		if !exists {
			t.Errorf("Subgraph %v missing in copied graph", id)
		}
		if copiedSubgraph.GetID() != originalSubgraph.GetID() {
			t.Errorf("Subgraph %v: expected ID %v, got %v", id, originalSubgraph.GetID(), copiedSubgraph.GetID())
		}
	}

	rankKeys := make([]string, 0, len(g.sameRank))
	for rank := range g.sameRank {
		rankKeys = append(rankKeys, rank)
	}
	sort.Strings(rankKeys)
	if len(clone.sameRank) != len(g.sameRank) {
		t.Errorf("Expected sameRank groups to be copied")
	}
	for _, rank := range rankKeys {
		originalNodes := g.sameRank[rank]
		copiedNodes, exists := clone.sameRank[rank]
		if !exists {
			t.Errorf("Same-rank group %v missing in copied graph", rank)
		}
		if len(copiedNodes) != len(originalNodes) {
			t.Errorf("Same-rank group %v: expected %d nodes, got %d", rank, len(originalNodes), len(copiedNodes))
		}
	}
}

func TestWalkEdgesStopsAcrossSubgraphs(t *testing.T) {
	g := NewGraph(Directed)
	for _, id := range []string{"left", "right"} {
		sub := g.Subgraph(id).Subgraph("nested")
		sub.Edge(sub.Node("a"), sub.Node("b"))
	}
	for _, tc := range []struct {
		name string
		keep bool
		want int
	}{
		{"stop", false, 1},
		{"continue", true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := 0
			g.WalkEdges(func(Edge) bool {
				n++
				return tc.keep
			})
			if n != tc.want {
				t.Errorf("visited %d edges, want %d", n, tc.want)
			}
		})
	}
}

// Edges are stored in the closest graph that contains both of their nodes,
// so a node of an edge or of a rank can be in a subgraph.
func TestDeepCopySubgraphNodes(t *testing.T) {
	g := NewGraph(Directed)
	one := g.Subgraph("one")
	two := g.Subgraph("two")
	nested := one.Subgraph("nested")
	g.Edge(one.Node("a"), two.Node("b"))
	g.Edge(g.Node("root"), nested.Node("c"))
	g.AddToSameRank("rank", g.Node("root"), two.Node("b"))
	if got, want := flatten(g.DeepCopy().String()), flatten(g.String()); got != want {
		t.Errorf("got [%[1]v:%[1]T] want [%[2]v:%[2]T]", got, want)
	}
}
