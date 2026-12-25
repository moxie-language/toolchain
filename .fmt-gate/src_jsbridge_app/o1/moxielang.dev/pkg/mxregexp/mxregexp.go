package mxregexp

import "moxieout/moxierun"

const (
	opChar  = int32(0)
	opAny   = int32(1)
	opClass = int32(2)
	opJmp   = int32(3)
	opSplit = int32(4)
	opBol   = int32(5)
	opEol   = int32(6)
	opMatch = int32(7)
)

type inst struct {
	op    int32
	ch    int32
	class []uint8
	next  int32
	a     int32
	b     int32
}

type patch struct {
	idx   int32
	field int32
}

type frag struct {
	start int32
	outs  []patch
}

type program struct {
	insts []inst
	start int32
}

func Match(pattern []byte, s []byte) (ok bool, err []byte) {
	pa := &parser{pat: []byte(pattern)}
	_ = pa
	f := pa.parseAlt()
	_ = f
	if int32(len(pa.err)) != 0 {
		return false, []byte(pa.err)
	}
	if pa.pos != int32(int32(len(pa.pat))) {
		return false, moxierun.Lit("unbalanced ')' in pattern")
	}
	m := pa.emit(inst{op: opMatch, next: -1, a: -1, b: -1})
	_ = m
	pa.patchAll(f.outs, m)
	p := &program{insts: pa.prog, start: f.start}
	_ = p
	return p.match([]byte(s)), moxierun.Lit("")
}

type parser struct {
	pat  []byte
	pos  int32
	prog []inst
	err  []byte
}

func (pa *parser) emit(in inst) (idx int32) {
	if pa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*parser).emit called on nil"))
	}
	idx = int32(int32(len(pa.prog)))
	growInsts(&pa.prog, in)
	return idx
}

func (pa *parser) patchAll(outs []patch, target int32) {
	if pa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*parser).patchAll called on nil"))
	}
	for i := int32(0); i < int32(int32(len(outs))); i++ {
		if outs[i].field == 0 {
			pa.prog[outs[i].idx].next = target
		} else {
			pa.prog[outs[i].idx].b = target
		}
	}
}

func joinPatches(x []patch, y []patch) (r []patch) {
	r = make([]patch, int32(int32(len(x)))+int32(int32(len(y))))
	for i := int32(0); i < int32(int32(len(x))); i++ {
		r[i] = x[i]
	}
	for i := int32(0); i < int32(int32(len(y))); i++ {
		r[int32(int32(len(x)))+i] = y[i]
	}
	return r
}

func (pa *parser) parseAlt() (f frag) {
	if pa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*parser).parseAlt called on nil"))
	}
	var r frag
	_ = r
	var sid int32
	_ = sid
	f = pa.parseConcat()
	for int32(len(pa.err)) == 0 && pa.pos < int32(int32(len(pa.pat))) && pa.pat[pa.pos] == '|' {
		pa.pos++
		r = pa.parseConcat()
		sid = pa.emit(inst{op: opSplit, ch: -1, next: -1, a: f.start, b: r.start})
		f = frag{start: sid, outs: joinPatches(f.outs, r.outs)}
	}
	return f
}

func (pa *parser) parseConcat() (f frag) {
	if pa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*parser).parseConcat called on nil"))
	}
	empty := true
	_ = empty
	var ch byte
	_ = ch
	var r frag
	_ = r
	var sid int32
	_ = sid
	for int32(len(pa.err)) == 0 && pa.pos < int32(int32(len(pa.pat))) {
		ch = pa.pat[pa.pos]
		if ch == '|' || ch == ')' {
			break
		}
		r = pa.parseRepeat()
		if int32(len(pa.err)) != 0 {
			break
		}
		if empty {
			f = r
			empty = false
		} else {
			pa.patchAll(f.outs, r.start)
			f = frag{start: f.start, outs: r.outs}
		}
	}
	if empty {

		sid = pa.emit(inst{op: opJmp, ch: -1, next: -1, a: -1, b: -1})
		f = frag{start: sid, outs: []patch{{idx: sid, field: 0}}}
	}
	return f
}

func (pa *parser) parseRepeat() (f frag) {
	if pa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*parser).parseRepeat called on nil"))
	}
	var ch byte
	_ = ch
	var sid int32
	_ = sid
	f = pa.parseAtom()
	if int32(len(pa.err)) != 0 {
		return f
	}
	for pa.pos < int32(int32(len(pa.pat))) {
		ch = pa.pat[pa.pos]

		if ch == '{' && pa.pos+1 < int32(int32(len(pa.pat))) && pa.pat[pa.pos+1] >= '0' && pa.pat[pa.pos+1] <= '9' {
			pa.err = moxierun.Lit("'{m,n}' repetition is not supported")
			return f
		}
		if ch != '*' && ch != '+' && ch != '?' {
			break
		}
		pa.pos++

		if pa.pos < int32(int32(len(pa.pat))) && pa.pat[pa.pos] == '?' {
			pa.pos++
		} else if pa.pos < int32(int32(len(pa.pat))) && (pa.pat[pa.pos] == '*' || pa.pat[pa.pos] == '+') {
			pa.err = moxierun.Lit("nested repetition operator")
			return f
		}
		sid = pa.emit(inst{op: opSplit, ch: -1, next: -1, a: f.start, b: -1})
		if ch == '+' {

			pa.patchAll(f.outs, sid)
			f = frag{start: f.start, outs: []patch{{idx: sid, field: 1}}}
			continue
		}
		if ch == '*' {
			pa.patchAll(f.outs, sid)
			f = frag{start: sid, outs: []patch{{idx: sid, field: 1}}}
			continue
		}
		f = frag{start: sid, outs: joinPatches(f.outs, []patch{{idx: sid, field: 1}})}
	}
	return f
}

func (pa *parser) parseAtom() (f frag) {
	if pa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*parser).parseAtom called on nil"))
	}
	var idx int32
	_ = idx
	if pa.pos >= int32(int32(len(pa.pat))) {
		return frag{start: -1, outs: []patch{}}
	}
	ch := pa.pat[pa.pos]
	_ = ch
	switch ch {
	case '(':
		pa.pos++
		if pa.pos < int32(int32(len(pa.pat))) && pa.pat[pa.pos] == '?' {
			pa.err = moxierun.Lit("'(?...)' flags are not supported")
			return frag{start: -1, outs: []patch{}}
		}
		inner := pa.parseAlt()
		if int32(len(pa.err)) != 0 {
			return frag{start: -1, outs: []patch{}}
		}
		if pa.pos >= int32(int32(len(pa.pat))) || pa.pat[pa.pos] != ')' {
			pa.err = moxierun.Lit("missing ')'")
			return frag{start: -1, outs: []patch{}}
		}
		pa.pos++
		return inner
	case ')':
		pa.err = moxierun.Lit("unbalanced ')' in pattern")
		return frag{start: -1, outs: []patch{}}
	case '[':
		return pa.parseClass()
	case '.':
		pa.pos++
		idx = pa.emit(inst{op: opAny, ch: -1, next: -1, a: -1, b: -1})
		return frag{start: idx, outs: []patch{{idx: idx, field: 0}}}
	case '^':
		pa.pos++
		idx = pa.emit(inst{op: opBol, ch: -1, next: -1, a: -1, b: -1})
		return frag{start: idx, outs: []patch{{idx: idx, field: 0}}}
	case '$':
		pa.pos++
		idx = pa.emit(inst{op: opEol, ch: -1, next: -1, a: -1, b: -1})
		return frag{start: idx, outs: []patch{{idx: idx, field: 0}}}
	case '*', '+', '?':
		pa.err = moxierun.Lit("missing operand before repeat operator")
		return frag{start: -1, outs: []patch{}}
	case '\\':
		return pa.parseEscape()
	}
	pa.pos++
	idx = pa.emit(inst{op: opChar, ch: int32(ch), next: -1, a: -1, b: -1})
	return frag{start: idx, outs: []patch{{idx: idx, field: 0}}}
}

func (pa *parser) parseEscape() (f frag) {
	if pa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*parser).parseEscape called on nil"))
	}
	pa.pos++
	if pa.pos >= int32(int32(len(pa.pat))) {
		pa.err = moxierun.Lit("trailing backslash")
		return frag{start: -1, outs: []patch{}}
	}
	ch := pa.pat[pa.pos]
	_ = ch
	pa.pos++
	switch ch {
	case 'd':
		return pa.classFrag(digitClass())
	case 'D':
		return pa.classFrag(invertClass(digitClass()))
	case 'w':
		return pa.classFrag(wordClass())
	case 'W':
		return pa.classFrag(invertClass(wordClass()))
	case 's':
		return pa.classFrag(spaceClass())
	case 'S':
		return pa.classFrag(invertClass(spaceClass()))
	case 'n':
		return pa.literal('\n')
	case 't':
		return pa.literal('\t')
	case 'r':
		return pa.literal('\r')
	case 'a':
		return pa.literal(7)
	case 'f':
		return pa.literal('\f')
	case 'v':
		return pa.literal(11)
	case 'b', 'B', 'A', 'z', 'Z', 'p', 'P', 'x', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		pa.err = moxierun.Lit("unsupported escape in pattern")
		return frag{start: -1, outs: []patch{}}
	}
	return pa.literal(ch)
}

func (pa *parser) literal(ch byte) (f frag) {
	if pa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*parser).literal called on nil"))
	}
	i := pa.emit(inst{op: opChar, ch: int32(ch), next: -1, a: -1, b: -1})
	_ = i
	return frag{start: i, outs: []patch{{idx: i, field: 0}}}
}

func (pa *parser) classFrag(cls []uint8) (f frag) {
	if pa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*parser).classFrag called on nil"))
	}
	i := pa.emit(inst{op: opClass, ch: -1, class: cls, next: -1, a: -1, b: -1})
	_ = i
	return frag{start: i, outs: []patch{{idx: i, field: 0}}}
}

func (pa *parser) parseClass() (f frag) {
	if pa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*parser).parseClass called on nil"))
	}
	pa.pos++
	cls := make([]uint8, 256)
	_ = cls
	negated := false
	_ = negated
	var ch byte
	_ = ch
	var ec byte
	_ = ec
	var hi byte
	_ = hi
	var b int32
	_ = b
	if pa.pos < int32(int32(len(pa.pat))) && pa.pat[pa.pos] == '^' {
		negated = true
		pa.pos++
	}
	first := true
	_ = first
	for {
		if pa.pos >= int32(int32(len(pa.pat))) {
			pa.err = moxierun.Lit("missing ']'")
			return frag{start: -1, outs: []patch{}}
		}
		ch = pa.pat[pa.pos]
		if ch == ']' && !first {
			pa.pos++
			break
		}
		first = false
		if ch == '\\' {
			pa.pos++
			if pa.pos >= int32(int32(len(pa.pat))) {
				pa.err = moxierun.Lit("trailing backslash")
				return frag{start: -1, outs: []patch{}}
			}
			ec = pa.pat[pa.pos]
			pa.pos++
			switch ec {
			case 'd':
				unionClass(cls, digitClass())
			case 'D':
				unionClass(cls, invertClass(digitClass()))
			case 'w':
				unionClass(cls, wordClass())
			case 'W':
				unionClass(cls, invertClass(wordClass()))
			case 's':
				unionClass(cls, spaceClass())
			case 'S':
				unionClass(cls, invertClass(spaceClass()))
			case 'n':
				cls['\n'] = 1
			case 't':
				cls['\t'] = 1
			case 'r':
				cls['\r'] = 1
			case 'a':
				cls[7] = 1
			case 'f':
				cls['\f'] = 1
			case 'v':
				cls[11] = 1
			case 'b':
				cls[8] = 1
			case 'A', 'z', 'Z', 'p', 'P', 'x', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				pa.err = moxierun.Lit("unsupported escape in class")
				return frag{start: -1, outs: []patch{}}
			default:
				cls[ec] = 1
			}
			continue
		}
		pa.pos++
		if pa.pos+1 < int32(int32(len(pa.pat))) && pa.pat[pa.pos] == '-' && pa.pat[pa.pos+1] != ']' {
			hi = pa.pat[pa.pos+1]
			pa.pos += 2
			if hi < ch {
				pa.err = moxierun.Lit("invalid character class range")
				return frag{start: -1, outs: []patch{}}
			}
			b = int32(ch)
			for b <= int32(hi) {
				cls[b] = 1
				b++
			}
			continue
		}
		cls[ch] = 1
	}
	if negated {
		for b = 0; b < 256; b++ {
			if cls[b] == 1 {
				cls[b] = 0
			} else {
				cls[b] = 1
			}
		}
	}
	return pa.classFrag(cls)
}

func digitClass() (c []uint8) {
	c = make([]uint8, 256)
	for b := int32('0'); b <= int32('9'); b++ {
		c[b] = 1
	}
	return c
}

func wordClass() (c []uint8) {
	c = make([]uint8, 256)
	for b := int32('0'); b <= int32('9'); b++ {
		c[b] = 1
	}
	for b := int32('A'); b <= int32('Z'); b++ {
		c[b] = 1
	}
	for b := int32('a'); b <= int32('z'); b++ {
		c[b] = 1
	}
	c['_'] = 1
	return c
}

func spaceClass() (c []uint8) {
	c = make([]uint8, 256)
	c['\t'] = 1
	c['\n'] = 1
	c['\f'] = 1
	c['\r'] = 1
	c[' '] = 1
	return c
}

func unionClass(dst []uint8, src []uint8) {
	for i := int32(0); i < 256; i++ {
		if src[i] == 1 {
			dst[i] = 1
		}
	}
}

func invertClass(src []uint8) (c []uint8) {
	c = make([]uint8, 256)
	for i := int32(0); i < 256; i++ {
		if src[i] != 1 {
			c[i] = 1
		}
	}
	return c
}

type vm struct {
	p     *program
	s     []byte
	seen  []int32
	stack []int32
}

func (p *program) match(s []byte) (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*program).match called on nil"))
	}
	n := int32(int32(len(p.insts)))
	_ = n
	v := &vm{p: p, s: []byte(s), seen: make([]int32, n), stack: make([]int32, n)}
	_ = v
	for i := int32(0); i < n; i++ {
		v.seen[i] = -1
	}
	clist := make([]int32, n)
	_ = clist
	nlist := make([]int32, n)
	_ = nlist
	clen := int32(0)
	_ = clen
	nlen := int32(0)
	_ = nlen
	gen := int32(0)
	_ = gen
	textLen := int32(int32(len(s)))
	_ = textLen
	for pos := int32(0); ; pos++ {
		gen++
		clen = v.add(clist, clen, p.start, pos, gen)
		for i := int32(0); i < clen; i++ {
			if p.insts[clist[i]].op == opMatch {
				return true
			}
		}
		if pos >= textLen {
			break
		}
		gen++
		nlen = 0
		c := s[pos]
		_ = c
		for i := int32(0); i < clen; i++ {
			in := p.insts[clist[i]]
			_ = in
			consumed := false
			_ = consumed
			switch in.op {
			case opChar:
				consumed = int32(c) == in.ch
			case opAny:
				consumed = c != '\n'
			case opClass:
				consumed = in.class[c] == 1
			}
			if consumed {
				nlen = v.add(nlist, nlen, in.next, pos+1, gen)
			}
		}
		clist, nlist = nlist, clist
		clen, nlen = nlen, 0
	}
	return false
}

func (v *vm) add(list []int32, len0 int32, pc int32, pos int32, gen int32) (out int32) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxregexp.(*vm).add called on nil"))
	}
	sp := int32(0)
	_ = sp
	var cur int32
	_ = cur
	var in inst
	_ = in
	v.seen[pc] = gen
	v.stack[sp] = pc
	sp++
	for sp > 0 {
		sp--
		cur = v.stack[sp]
		in = v.p.insts[cur]
		switch in.op {
		case opJmp:
			if v.seen[in.next] != gen {
				v.seen[in.next] = gen
				v.stack[sp] = in.next
				sp++
			}
		case opSplit:
			if v.seen[in.a] != gen {
				v.seen[in.a] = gen
				v.stack[sp] = in.a
				sp++
			}
			if v.seen[in.b] != gen {
				v.seen[in.b] = gen
				v.stack[sp] = in.b
				sp++
			}
		case opBol:
			if pos == 0 && v.seen[in.next] != gen {
				v.seen[in.next] = gen
				v.stack[sp] = in.next
				sp++
			}
		case opEol:
			if pos == int32(int32(len(v.s))) && v.seen[in.next] != gen {
				v.seen[in.next] = gen
				v.stack[sp] = in.next
				sp++
			}
		default:
			list[len0] = cur
			len0++
		}
	}
	return len0
}
//mxtogo:generated stringer
func (v inst) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v patch) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v frag) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v program) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v parser) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v vm) String() string {
	return string(moxierun.Render(v))
}
