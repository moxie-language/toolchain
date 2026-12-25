package profile

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/slices"
)

type Options struct {
	SampleValue       func(s []int64) int64
	SampleMeanDivisor func(s []int64) int64
	DropNegative      bool
	KeptNodes         *moxierun.Map[NodeInfo, bool]
}

type Node struct {
	Info     NodeInfo
	Function *Node
	Flat     int64
	FlatDiv  int64
	Cum      int64
	CumDiv   int64
	In       []*Edge
	Out      []*Edge
}

type Graph struct {
	Nodes []*Node
}

func (n *Node) FlatValue() (v int64) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Node).FlatValue called on nil"))
	}
	if n.FlatDiv == 0 {
		return n.Flat
	}
	return n.Flat / n.FlatDiv
}

func (n *Node) CumValue() (v int64) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Node).CumValue called on nil"))
	}
	if n.CumDiv == 0 {
		return n.Cum
	}
	return n.Cum / n.CumDiv
}

func (n *Node) AddToEdge(to *Node, v int64, residual bool, inline bool) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Node).AddToEdge called on nil"))
	}
	n.AddToEdgeDiv(to, 0, v, residual, inline)
}

func (n *Node) AddToEdgeDiv(to *Node, dv int64, v int64, residual bool, inline bool) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Node).AddToEdgeDiv called on nil"))
	}
	if e := edgeMapFindTo(n.Out, to); e != nil {
		e.WeightDiv += dv
		e.Weight += v
		if residual {
			e.Residual = true
		}
		if !inline {
			e.Inline = false
		}
		return
	}
	info := &Edge{Src: n, Dest: to, WeightDiv: dv, Weight: v, Residual: residual, Inline: inline}
	_ = info
	n.Out = edgeMapAdd(n.Out, info)
	to.In = edgeMapAdd(to.In, info)
}

type NodeInfo struct {
	Name      []byte
	Address   uint64
	StartLine int32
	Lineno    int32
}

func (i *NodeInfo) PrintableName() (out []byte) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*NodeInfo).PrintableName called on nil"))
	}
	return []byte(bytes.Join(i.NameComponents(), moxierun.Lit(" ")))
}

func (i *NodeInfo) NameComponents() (out [][]byte) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*NodeInfo).NameComponents called on nil"))
	}
	var name [][]byte
	_ = name
	if i.Address != 0 {
		name = moxierun.Push(name, fmt.Sprintf(moxierun.Lit("%016x"), i.Address))
	}
	if fun := i.Name; int32(len(fun)) != 0 {
		name = moxierun.Push(name, fun)
	}
	switch {
	case i.Lineno != 0:

		name = moxierun.Push(name, fmt.Sprintf(moxierun.Lit(":%d"), i.Lineno))
	case !moxierun.BytesEqual(i.Name, moxierun.Lit("")):

	default:

		name = moxierun.Push(name, moxierun.Lit("<unknown>"))
	}
	return name
}

func nodeMapFindOrInsertNode(nm *moxierun.Map[NodeInfo, *Node], info NodeInfo, kept *moxierun.Map[NodeInfo, bool]) (node *Node) {
	if kept != nil {
		if _, ok := kept.GetOK(info); !ok {
			return nil
		}
	}
	if existing, ok := nm.GetOK(info); ok {
		return existing
	}
	n := &Node{Info: info}
	_ = n
	nm.Set(info, n)
	if info.Address == 0 && info.Lineno == 0 {

		n.Function = n
		return n
	}

	info.Address = 0
	info.Lineno = 0
	n.Function = nodeMapFindOrInsertNode(nm, info, nil)
	return n
}

func edgeMapFindTo(em []*Edge, n *Node) (found *Edge) {
	for _, e := range em {
		_ = e
		if e.Dest == n {
			return e
		}
	}
	return nil
}

func edgeMapAdd(em []*Edge, e *Edge) (out []*Edge) {
	out = moxierun.Push(em, e)
	return
}

func edgeMapDelete(em []*Edge, e *Edge) (out []*Edge) {
	for __moxie_i, edge := range em {
		_ = __moxie_i
		_ = edge
		var i int32 = int32(__moxie_i)
		_ = i
		if edge == e {
			em[i] = em[int32(len(em))-1]
			return moxierun.Reslice(em, int32(0), int32(int32(len(em))-1))
		}
	}
	return em
}

type Edge struct {
	Src       *Node
	Dest      *Node
	Weight    int64
	WeightDiv int64
	Residual  bool
	Inline    bool
}

func (e *Edge) WeightValue() (v int64) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Edge).WeightValue called on nil"))
	}
	if e.WeightDiv == 0 {
		return e.Weight
	}
	return e.Weight / e.WeightDiv
}

func NewGraph(prof *Profile, o *Options) (g *Graph) {
	nodes, locMap := CreateNodes(prof, o)
	_ = nodes
	_ = locMap
	seenNode := map[*Node]bool{}
	_ = seenNode
	seenEdge := map[nodePair]bool{}
	_ = seenEdge
	for _, sample := range prof.Sample {
		_ = sample
		var w, dw int64
		_ = w
		_ = dw
		w = o.SampleValue(sample.Value)
		if o.SampleMeanDivisor != nil {
			dw = o.SampleMeanDivisor(sample.Value)
		}
		if dw == 0 && w == 0 {
			continue
		}
		clear(seenNode)
		clear(seenEdge)
		var parent *Node
		_ = parent

		residual := false
		_ = residual
		var i int32 = 1
		_ = i
		if last := int32(int32(len(sample.Location)) - 1); last < i {
			i = last
		}
		for ; i >= 0; i-- {
			l := sample.Location[i]
			_ = l
			locNodes := locMap.get(l.ID)
			_ = locNodes
			for ni := int32(int32(len(locNodes)) - 1); ni >= 0; ni-- {
				n := locNodes[ni]
				_ = n
				if n == nil {
					residual = true
					continue
				}

				_, sawNode := seenNode[n]
				_ = sawNode
				if !sawNode {
					seenNode[n] = true
					n.addSample(dw, w, false)
				}

				if (!sawNode || !seenEdge[nodePair{n, parent}]) && parent != nil && n != parent {
					seenEdge[nodePair{n, parent}] = true
					parent.AddToEdgeDiv(n, dw, w, residual, ni != int32(len(locNodes))-1)
				}
				parent = n
				residual = false
			}
		}
		if parent != nil && !residual {

			parent.addSample(dw, w, true)
		}
	}
	return selectNodesForGraph(nodes, o.DropNegative)
}

func selectNodesForGraph(nodes []*Node, dropNegative bool) (g *Graph) {

	gNodes := make([]*Node, 0, int32(len(nodes)))
	_ = gNodes
	for _, n := range nodes {
		_ = n
		if n == nil {
			continue
		}
		if n.Cum == 0 && n.Flat == 0 {
			continue
		}
		if dropNegative && isNegative(n) {
			continue
		}
		gNodes = moxierun.Push(gNodes, n)
	}
	return &Graph{gNodes}
}

type nodePair struct {
	src  *Node
	dest *Node
}

func isNegative(n *Node) (neg bool) {
	switch {
	case n.Flat < 0:
		return true
	case n.Flat == 0 && n.Cum < 0:
		return true
	default:
		return false
	}
	panic("moxie: unreachable")
}

type locationMap struct {
	s [][]*Node
	m map[uint64][]*Node
}

func (l *locationMap) add(id uint64, n []*Node) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*locationMap).add called on nil"))
	}
	if id < uint64(int32(len(l.s))) {
		l.s[id] = n
	} else {
		l.m[id] = n
	}
}

func (l *locationMap) get(id uint64) (nodes []*Node) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*locationMap).get called on nil"))
	}
	if id < uint64(int32(len(l.s))) {
		return l.s[id]
	} else {
		return l.m[id]
	}
	panic("moxie: unreachable")
}

func CreateNodes(prof *Profile, o *Options) (nodes []*Node, lm locationMap) {
	locations := locationMap{make([][]*Node, int32(len(prof.Location))+1), map[uint64][]*Node{}}
	_ = locations
	nm := moxierun.MapLit[NodeInfo, *Node]()
	_ = nm
	for _, l := range prof.Location {
		_ = l
		lines := l.Line
		_ = lines
		if int32(len(lines)) == 0 {
			lines = []Line{{}}
		}
		ns := make([]*Node, int32(len(lines)))
		_ = ns
		for __moxie_i := range lines {
			_ = __moxie_i
			var ln int32 = int32(__moxie_i)
			_ = ln
			ns[ln] = nodeMapFindOrInsertLine(nm, l, lines[ln], o)
		}
		locations.add(l.ID, ns)
	}
	return moxierun.Clone(nodeMapNodes(nm)), moxierun.Clone(locations)
}

func nodeMapNodes(nm *moxierun.Map[NodeInfo, *Node]) (nodes []*Node) {
	nodes = make([]*Node, 0, int32(nm.Len()))
	for _, __moxie_entry := range nm.Entries() {
		_ = __moxie_entry
		n := __moxie_entry.V
		_ = n
		nodes = moxierun.Push(nodes, n)
	}
	return nodes
}

func nodeMapFindOrInsertLine(nm *moxierun.Map[NodeInfo, *Node], l *Location, li Line, o *Options) (node *Node) {
	var objfile []byte
	_ = objfile
	if m := l.Mapping; m != nil && int32(len(m.File)) != 0 {
		objfile = m.File
	}
	if ni := nodeInfo(l, li, objfile, o); ni != nil {
		return nodeMapFindOrInsertNode(nm, *ni, o.KeptNodes)
	}
	return nil
}

func nodeInfo(l *Location, line Line, objfile []byte, o *Options) (ni *NodeInfo) {
	if line.Function == nil {
		return &NodeInfo{Address: l.Address}
	}
	ni = &NodeInfo{Address: l.Address, Lineno: int32(line.Line), Name: line.Function.Name}
	ni.StartLine = int32(line.Function.StartLine)
	return ni
}

func nodesSum(ns []*Node) (flat int64, cum int64) {
	for _, n := range ns {
		_ = n
		flat += n.Flat
		cum += n.Cum
	}
	return flat, cum
}

func (n *Node) addSample(dw int64, w int64, flat bool) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Node).addSample called on nil"))
	}

	if flat {
		n.FlatDiv += dw
		n.Flat += w
	} else {
		n.CumDiv += dw
		n.Cum += w
	}
}

func (g Graph) String() (str string) {
	var s [][]byte
	_ = s
	nodeIndex := map[*Node]int32{}
	_ = nodeIndex
	for __moxie_i, n := range g.Nodes {
		_ = __moxie_i
		_ = n
		var i int32 = int32(__moxie_i)
		_ = i
		nodeIndex[n] = i + 1
	}
	for __moxie_i, n := range g.Nodes {
		_ = __moxie_i
		_ = n
		var i int32 = int32(__moxie_i)
		_ = i
		name := n.Info.PrintableName()
		_ = name
		var in, out []int32
		_ = in
		_ = out
		for _, from := range n.In {
			_ = from
			in = moxierun.Push(in, nodeIndex[from.Src])
		}
		for _, to := range n.Out {
			_ = to
			out = moxierun.Push(out, nodeIndex[to.Dest])
		}
		s = moxierun.Push(s, fmt.Sprintf(moxierun.Lit("%d: %s[flat=%d cum=%d] %s -> %s "), i+1, name, n.Flat, n.Cum, int32sHex(in), int32sText(out)))
	}
	return string(bytes.Join(s, moxierun.Lit("\n")))
}

func int32sText(xs []int32) (s []byte) {
	s = moxierun.Lit("[")
	for __moxie_i, x := range xs {
		_ = __moxie_i
		_ = x
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(" "))
		}
		s = moxierun.Concat([]byte(s), []byte(moxierun.Text(x)))
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("]")))
}

func int32sHex(xs []int32) (s []byte) {
	s = moxierun.Lit("[")
	for __moxie_i, x := range xs {
		_ = __moxie_i
		_ = x
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(" "))
		}
		s = moxierun.Concat([]byte(s), []byte(hexUint32(uint32(x))))
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("]")))
}

func hexUint32(v uint32) (s []byte) {
	var digits = moxierun.Lit("0123456789abcdef")
	_ = digits
	s = moxierun.Lit("")
	for shift := int32(28); shift >= 0; shift -= 4 {
		d := (v >> uint32(shift)) & 0xf
		_ = d
		if d != 0 || int32(len(s)) > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Reslice(digits, int32(d), int32(d+1)))
		}
	}
	if int32(len(s)) == 0 {
		return moxierun.Lit("0")
	}
	return []byte(s)
}

func edgeMapSort(em []*Edge) (out []*Edge) {
	out = make([]*Edge, 0, int32(len(em)))
	for _, w := range em {
		_ = w
		out = moxierun.Push(out, w)
	}
	slices.SortFunc(out, edgeCompare)
	return out
}

func edgeMapSum(em []*Edge) (sum int64) {
	for _, edge := range em {
		_ = edge
		sum += edge.Weight
	}
	return sum
}

func edgeCompare(a *Edge, b *Edge) (ord int32) {
	if a.Weight != b.Weight {
		aw := abs64(a.Weight)
		_ = aw
		bw := abs64(b.Weight)
		_ = bw
		if aw > bw {
			return -1
		}
		if aw < bw {
			return 1
		}
		return 0
	}
	from1 := a.Src.Info.PrintableName()
	_ = from1
	from2 := b.Src.Info.PrintableName()
	_ = from2
	if !moxierun.BytesEqual(from1, from2) {
		if moxierun.BytesLess(from1, from2) {
			return -1
		}
		return 1
	}
	to1 := a.Dest.Info.PrintableName()
	_ = to1
	to2 := b.Dest.Info.PrintableName()
	_ = to2
	if moxierun.BytesLess(to1, to2) {
		return -1
	}
	if moxierun.BytesLess(to2, to1) {
		return 1
	}
	return 0
}

func abs64(i int64) (v int64) {
	if i < 0 {
		return -i
	}
	return i
}

//mxtogo:generated stringer
func (v Options) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Node) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v NodeInfo) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Edge) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nodePair) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v locationMap) String() string {
	return string(moxierun.Render(v))
}
