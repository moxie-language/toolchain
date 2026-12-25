package dag

import "moxieout/moxierun"

func (g *Graph) Transpose() {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*Graph).Transpose called on nil"))
	}
	old := g.edges
	_ = old
	g.edges = map[string]map[string]bool{}
	for _, n := range g.Nodes {
		_ = n
		g.edges[string(n)] = map[string]bool{}
	}
	for _, from := range moxierun.SortedKeys(old) {
		_ = from
		tos := old[from]
		_ = tos
		for _, to := range moxierun.SortedKeys(tos) {
			_ = to
			g.edges[string(to)][string(from)] = true
		}
	}

}

type topoVisit struct {
	g     *Graph
	marks map[string]bool
	topo  [][]byte
}

func (v *topoVisit) visit(n []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*topoVisit).visit called on nil"))
	}
	if v.marks[string(n)] {
		return
	}
	for _, to := range v.g.Edges(n) {
		_ = to
		v.visit(to)
	}
	v.marks[string(n)] = true
	v.topo = moxierun.Push(v.topo, n)
}

func (g *Graph) Topo() (out [][]byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*Graph).Topo called on nil"))
	}
	v := &topoVisit{g: g, marks: map[string]bool{}, topo: make([][]byte, 0, int32(len(g.Nodes)))}
	_ = v
	for _, root := range g.Nodes {
		_ = root
		v.visit(root)
	}
	out = v.topo
	for i, j := int32(0), int32(int32(len(out))-1); i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func (g *Graph) TransitiveReduction() {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*Graph).TransitiveReduction called on nil"))
	}

	for _, i := range g.Nodes {
		_ = i
		for _, j := range g.Nodes {
			_ = j
			if g.HasEdge(i, j) {
				for _, k := range g.Nodes {
					_ = k
					if g.HasEdge(j, k) {
						g.DelEdge(i, k)
					}
				}
			}
		}
	}
}
//mxtogo:generated stringer
func (v topoVisit) String() string {
	return string(moxierun.Render(v))
}
