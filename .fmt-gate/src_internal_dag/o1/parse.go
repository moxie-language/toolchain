package dag

import (
	"moxieout/bytes"
	"moxieout/cmp"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/slices"
)

type Graph struct {
	Nodes   [][]byte
	byLabel map[string]int32
	edges   map[string]map[string]bool
}

func newGraph() (out *Graph) {
	return &Graph{byLabel: map[string]int32{}, edges: map[string]map[string]bool{}}
}

func (g *Graph) addNode(label []byte) (added bool) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*Graph).addNode called on nil"))
	}
	if _, ok := g.byLabel[string(label)]; ok {
		return false
	}
	g.byLabel[string(label)] = int32(len(g.Nodes))
	g.Nodes = moxierun.Push(g.Nodes, label)
	g.edges[string(label)] = map[string]bool{}
	return true
}

func (g *Graph) AddEdge(from []byte, to []byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*Graph).AddEdge called on nil"))
	}
	g.edges[string(from)][string(to)] = true
}

func (g *Graph) DelEdge(from []byte, to []byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*Graph).DelEdge called on nil"))
	}
	delete(g.edges[string(from)], string(to))
}

func (g *Graph) HasEdge(from []byte, to []byte) (okay bool) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*Graph).HasEdge called on nil"))
	}
	return g.edges[string(from)] != nil && g.edges[string(from)][string(to)]
}

type edgePos struct {
	label []byte
	pos   int32
}

func edgePosCmp(a edgePos, b edgePos) (c int32) {
	return cmp.Compare(a.pos, b.pos)
}

func (g *Graph) Edges(from []byte) (out [][]byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*Graph).Edges called on nil"))
	}
	n := int32(int32(len(g.edges[string(from)])))
	_ = n
	pos := make([]edgePos, n)
	_ = pos
	i := int32(0)
	_ = i
	for _, k := range moxierun.SortedKeys(g.edges[string(from)]) {
		_ = k
		pos[i] = edgePos{label: []byte(k), pos: g.byLabel[string(k)]}
		i++
	}

	slices.SortFunc(pos, edgePosCmp)
	out = make([][]byte, n)
	for __moxie_i := range pos {
		_ = __moxie_i
		var j int32 = int32(__moxie_i)
		_ = j
		out[j] = pos[j].label
	}
	return out
}

func errorf(errs [][]byte, format []byte, a ...fmt.Stringer) (out [][]byte) {
	out = errs
	out = moxierun.Push(out, fmt.Sprintf(format, moxierun.AnySlice(a)...))
	return out
}

func Parse(dag []byte) (out *Graph, err error) {
	g := newGraph()
	_ = g
	disallowed := []rule{}
	_ = disallowed
	rules, rerr := parseRules(dag)
	_ = rules
	_ = rerr
	if rerr != nil {
		return nil, rerr
	}

	var errs [][]byte
	_ = errs
	for _, r := range rules {
		_ = r
		if moxierun.BytesEqual(r.op, moxierun.Lit("!<")) {
			disallowed = moxierun.Push(disallowed, r)
			continue
		}
		for _, def := range r.def {
			_ = def
			if moxierun.BytesEqual(def, moxierun.Lit("NONE")) {
				errs = errorf(errs, moxierun.Lit("NONE cannot be a predecessor"))
				continue
			}
			if !g.addNode(def) {
				errs = errorf(errs, moxierun.Lit("multiple definitions for %s"), moxierun.AsStringer(def))
			}
			for _, less := range r.less {
				_ = less
				if moxierun.BytesEqual(less, moxierun.Lit("NONE")) {
					continue
				}
				if _, ok := g.byLabel[string(less)]; !ok {
					errs = errorf(errs, moxierun.Lit("use of %s before its definition"), moxierun.AsStringer(less))
				} else {
					g.AddEdge(def, less)
				}
			}
		}
	}
	for _, __moxie_key := range moxierun.SortedKeys(g.edges) {
		_ = __moxie_key
		tos := g.edges[__moxie_key]
		_ = tos
		for _, to := range moxierun.SortedKeys(tos) {
			_ = to
			if g.edges[string(to)] == nil {
				errs = errorf(errs, moxierun.Lit("missing definition for %s"), moxierun.AsStringer(to))
			}
		}
	}

	for _, k := range g.Nodes {
		_ = k
		for _, i := range g.Nodes {
			_ = i
			for _, j := range g.Nodes {
				_ = j
				if !moxierun.BytesEqual(i, k) && !moxierun.BytesEqual(k, j) && g.HasEdge(i, k) && g.HasEdge(k, j) {
					if moxierun.BytesEqual(i, j) {

						errs = errorf(errs, moxierun.Lit("graph cycle: %s < %s < %s"), moxierun.AsStringer(j), moxierun.AsStringer(k), moxierun.AsStringer(i))
					}
					g.AddEdge(i, j)
				}
			}
		}
	}

	for _, bad := range disallowed {
		_ = bad
		for _, less := range bad.less {
			_ = less
			for _, def := range bad.def {
				_ = def
				if g.HasEdge(def, less) {
					errs = errorf(errs, moxierun.Lit("graph edge assertion failed: %s !< %s"), moxierun.AsStringer(less), moxierun.AsStringer(def))
				}
			}
		}
	}
	if int32(len(errs)) > 0 {
		return nil, fmt.Errorf(moxierun.Lit("%s"), bytes.Join(errs, moxierun.Lit("\n")))
	}
	return g, nil
}

type rule struct {
	less [][]byte
	op   []byte
	def  [][]byte
}

func parseRules(rules []byte) (out []rule, err error) {
	p := &rulesParser{lineno: 1, text: rules}
	_ = p
	var prev [][]byte
	_ = prev
	var op []byte
	_ = op
	for {
		list, tok := p.nextList()
		_ = list
		_ = tok
		if int32(len(tok)) == 0 {
			if prev == nil {
				break
			}
			p.syntaxError(moxierun.Lit("unexpected EOF"))
		}
		if prev != nil {
			out = moxierun.Push(out, rule{prev, op, list})
		}
		prev = list
		if moxierun.BytesEqual(tok, moxierun.Lit(";")) {
			prev = nil
			op = moxierun.Lit("")
			continue
		}
		if !moxierun.BytesEqual(tok, moxierun.Lit("<")) && !moxierun.BytesEqual(tok, moxierun.Lit("!<")) {
			p.syntaxError(moxierun.Lit("missing <"))
		}
		op = tok
	}
	return moxierun.Clone(out), err
}

type rulesParser struct {
	lineno   int32
	lastWord []byte
	text     []byte
	pos      int32
}

func (p *rulesParser) syntaxError(msg []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*rulesParser).syntaxError called on nil"))
	}
	moxierun.Fatal(fmt.Sprintf(moxierun.Lit("parsing graph: line %d: syntax error: %s near %s"), p.lineno, msg, p.lastWord))
}

func (p *rulesParser) nextList() (list [][]byte, token []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*rulesParser).nextList called on nil"))
	}
	for {
		tok := p.nextToken()
		_ = tok
		switch {
		case moxierun.BytesEqual(tok, moxierun.Lit("")):
			if int32(len(list)) == 0 {
				return nil, moxierun.Lit("")
			}
			p.syntaxError(moxierun.Lit("bad list syntax"))
		case moxierun.BytesEqual(tok, moxierun.Lit(",")), moxierun.BytesEqual(tok, moxierun.Lit("<")), moxierun.BytesEqual(tok, moxierun.Lit("!<")), moxierun.BytesEqual(tok, moxierun.Lit(";")):
			p.syntaxError(moxierun.Lit("bad list syntax"))
		}
		list = moxierun.Push(list, tok)
		tok = p.nextToken()
		if !moxierun.BytesEqual(tok, moxierun.Lit(",")) {
			return moxierun.Clone(list), []byte(tok)
		}
	}
	panic("moxie: unreachable")
}

func (p *rulesParser) nextToken() (token []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dag.(*rulesParser).nextToken called on nil"))
	}

	var t []byte
	_ = t
	var i int32
	_ = i
	for {
		if p.pos == int32(len(p.text)) {
			return moxierun.Lit("")
		}
		switch p.text[p.pos] {
		case ';', ',', '<':
			t = moxierun.Reslice(p.text, int32(p.pos), int32(p.pos+1))
			p.pos++
			return []byte(t)
		case '!':
			if int32(len(p.text))-p.pos < 2 || p.text[p.pos+1] != '<' {
				p.syntaxError(moxierun.Lit("unexpected token !"))
			}
			p.pos += 2
			return moxierun.Lit("!<")
		case '#':
			i = bytes.IndexByteFrom(p.text, p.pos, '\n')
			if i < 0 {
				i = int32(len(p.text))
			}
			p.pos = i
			continue
		case '\n':
			p.lineno++
			p.pos++
			continue
		case ' ', '\t':
			p.pos++
			continue
		default:
			i = bytes.IndexAnyFrom(p.text, p.pos, moxierun.Lit("!;,<#\n \t"))
			if i < 0 {
				i = int32(len(p.text))
			}
			t = moxierun.Reslice(p.text, int32(p.pos), int32(i))
			p.pos = i
			p.lastWord = t
			return []byte(t)
		}
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v Graph) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v edgePos) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v rule) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v rulesParser) String() string {
	return string(moxierun.Render(v))
}
