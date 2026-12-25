package token

import "moxieout/moxierun"

var PosMax uint32 = 1 << 30

var Linebase uint32 = 1

var Colbase uint32 = 1

type Pos struct {
	base *PosBase
	line uint32
	col  uint32
}

func MakePos(base *PosBase, line uint32, col uint32) (p Pos) {
	return Pos{base, sat32(line), sat32(col)}
}

func (pos *Pos) Pos() (p Pos) {
	if pos == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*Pos).Pos called on nil"))
	}
	return *pos
}

func (pos *Pos) IsKnown() (ok bool) {
	if pos == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*Pos).IsKnown called on nil"))
	}
	return pos.line > 0
}

func (pos *Pos) Base() (p *PosBase) {
	if pos == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*Pos).Base called on nil"))
	}
	return pos.base
}

func (pos *Pos) Line() (n uint32) {
	if pos == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*Pos).Line called on nil"))
	}
	return pos.line
}

func (pos *Pos) Col() (n uint32) {
	if pos == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*Pos).Col called on nil"))
	}
	return pos.col
}

func (pos *Pos) FileBase() (p *PosBase) {
	if pos == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*Pos).FileBase called on nil"))
	}
	b := pos.base
	_ = b
	for b != nil && b != b.pos.base {
		b = b.pos.base
	}
	return b
}

func (pos *Pos) RelFilename() (s []byte) {
	if pos == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*Pos).RelFilename called on nil"))
	}
	return []byte(pos.base.Filename())
}

func (pos *Pos) RelLine() (n uint32) {
	if pos == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*Pos).RelLine called on nil"))
	}
	b := pos.base
	_ = b
	if b.Line() == 0 {
		return 0
	}
	bp := b.Pos()
	_ = bp
	return b.Line() + (pos.Line() - bp.Line())
}

func (pos *Pos) RelCol() (n uint32) {
	if pos == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*Pos).RelCol called on nil"))
	}
	b := pos.base
	_ = b
	if b.Col() == 0 {
		return 0
	}
	bp := b.Pos()
	_ = bp
	if pos.Line() == bp.Line() {
		return b.Col() + (pos.Col() - bp.Col())
	}
	return pos.Col()
}

func (p *Pos) Cmp(q Pos) (n int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*Pos).Cmp called on nil"))
	}
	pname := []byte(p.RelFilename())
	_ = pname
	qname := []byte(q.base.Filename())
	_ = qname
	switch {
	case moxierun.BytesLess([]byte(pname), []byte(qname)):
		return -1
	case moxierun.BytesLess([]byte(qname), []byte(pname)):
		return +1
	}
	pline := p.Line()
	_ = pline
	qline := q.line
	_ = qline
	switch {
	case pline < qline:
		return -1
	case pline > qline:
		return +1
	}
	pcol := p.Col()
	_ = pcol
	qcol := q.col
	_ = qcol
	switch {
	case pcol < qcol:
		return -1
	case pcol > qcol:
		return +1
	}
	return 0
}

func (pos Pos) String() (s string) {
	rel := position_{[]byte(pos.RelFilename()), pos.RelLine(), pos.RelCol()}
	_ = rel
	bp := func() Pos {
		__moxie_recv := pos.Base()
		_ = __moxie_recv
		return __moxie_recv.Pos()
	}()
	_ = bp
	abs := position_{[]byte(bp.RelFilename()), pos.Line(), pos.Col()}
	_ = abs
	s = string(rel.String())
	if !moxierun.BytesEqual([]byte(rel.filename), []byte(abs.filename)) || rel.line != abs.line || rel.col != abs.col {
		s = string(moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit("["), []byte(abs.String()), moxierun.Lit("]")}))
	}
	return string(s)
}

type position_ struct {
	filename []byte
	line     uint32
	col      uint32
}

func (p position_) String() (s string) {
	if p.line == 0 {
		if int32(len(p.filename)) == 0 {
			return string(moxierun.Lit("<unknown position>"))
		}
		return string(p.filename)
	}
	if p.col == 0 {
		return string(moxierun.ConcatN([][]byte{[]byte(p.filename), moxierun.Lit(":"), []byte(SimpleItoaU32(p.line))}))
	}
	return string(moxierun.ConcatN([][]byte{[]byte(p.filename), moxierun.Lit(":"), []byte(SimpleItoaU32(p.line)), moxierun.Lit(":"), []byte(SimpleItoaU32(p.col))}))
}

func SimpleItoaU32(n uint32) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	buf := make([]byte, 0, 10)
	_ = buf
	for n > 0 {
		growU8s(&buf, byte('0'+n%10))
		n /= 10
	}
	for i, j := int32(0), int32(int32(len(buf))-1); i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return []byte(buf)
}

type PosBase struct {
	pos      Pos
	filename []byte
	line     uint32
	col      uint32
	trimmed  bool
}

func NewFileBase(filename []byte) (p *PosBase) {
	return NewTrimmedFileBase([]byte(filename), false)
}

func NewTrimmedFileBase(filename []byte, trimmed bool) (p *PosBase) {
	base := &PosBase{MakePos(nil, Linebase, Colbase), []byte(filename), Linebase, Colbase, trimmed}
	_ = base
	base.pos.base = base
	return base
}

func NewLineBase(pos Pos, filename []byte, trimmed bool, line uint32, col uint32) (p *PosBase) {
	return &PosBase{pos, []byte(filename), sat32(line), sat32(col), trimmed}
}

func (base *PosBase) IsFileBase() (ok bool) {
	if base == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*PosBase).IsFileBase called on nil"))
	}
	if base == nil {
		return false
	}
	return base.pos.base == base
}

func (base *PosBase) Pos() (_ Pos) {
	if base == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*PosBase).Pos called on nil"))
	}
	if base == nil {
		return
	}
	return base.pos
}

func (base *PosBase) Filename() (s []byte) {
	if base == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*PosBase).Filename called on nil"))
	}
	if base == nil {
		return moxierun.Lit("")
	}
	return []byte(base.filename)
}

func (base *PosBase) Line() (n uint32) {
	if base == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*PosBase).Line called on nil"))
	}
	if base == nil {
		return 0
	}
	return base.line
}

func (base *PosBase) Col() (n uint32) {
	if base == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*PosBase).Col called on nil"))
	}
	if base == nil {
		return 0
	}
	return base.col
}

func (base *PosBase) Trimmed() (ok bool) {
	if base == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: token.(*PosBase).Trimmed called on nil"))
	}
	if base == nil {
		return false
	}
	return base.trimmed
}

func sat32(x uint32) (n uint32) {
	if x > PosMax {
		return PosMax
	}
	return uint32(x)
}
//mxtogo:generated stringer
func (v PosBase) String() string {
	return string(moxierun.Render(v))
}
