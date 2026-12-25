package bidi

import (
	"moxieout/bytes"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type Direction int32

const (
	LeftToRight Direction = 0

	RightToLeft = Direction(1)

	Mixed = Direction(2)

	Neutral = Direction(3)
)

type options struct {
	defaultDirection Direction
}

type Option interface {
	applyTo(o *options)
}

type optionDefaultDirection struct {
	d Direction
}

func (x *optionDefaultDirection) applyTo(o *options) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*optionDefaultDirection).applyTo called on nil"))
	}
	o.defaultDirection = x.d
}

func DefaultDirection(d Direction) (out Option) {
	return func() Option {
		__moxie_iface_tmp := optionDefaultDirection{d: d}
		return &__moxie_iface_tmp
	}()
}

type Paragraph struct {
	p          []byte
	o          Ordering
	opts       []Option
	types      []Class
	pairTypes  []bracketType
	pairValues []rune
	runes      []rune
	options    options
}

func (p *Paragraph) prepareInput() (n int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Paragraph).prepareInput called on nil"))
	}
	p.runes = bytes.Runes(p.p)
	var bytecount int32 = 0
	_ = bytecount

	p.pairTypes = nil
	p.pairValues = nil
	p.types = nil

	var props Properties
	_ = props
	var i int32
	_ = i
	var cls Class
	_ = cls
	for _, r := range p.runes {
		_ = r
		props, i = LookupRune(r)
		bytecount += i
		cls = props.Class()
		if cls == B {
			return bytecount, nil
		}
		p.types = moxierun.Push(p.types, cls)
		if props.IsOpeningBracket() {
			p.pairTypes = moxierun.Push(p.pairTypes, bpOpen)
			p.pairValues = moxierun.Push(p.pairValues, r)
		} else if props.IsBracket() {

			p.pairTypes = moxierun.Push(p.pairTypes, bpClose)
			p.pairValues = moxierun.Push(p.pairValues, r)
		} else {
			p.pairTypes = moxierun.Push(p.pairTypes, bpNone)
			p.pairValues = moxierun.Push(p.pairValues, 0)
		}
	}
	return bytecount, nil
}

func (p *Paragraph) SetBytes(b []byte, opts ...Option) (n int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Paragraph).SetBytes called on nil"))
	}
	p.p = b
	p.opts = opts
	return p.prepareInput()
}

func (p *Paragraph) SetString(s []byte, opts ...Option) (n int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Paragraph).SetString called on nil"))
	}
	p.p = []byte(s)
	p.opts = opts
	return p.prepareInput()
}

func (p *Paragraph) IsLeftToRight() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Paragraph).IsLeftToRight called on nil"))
	}
	return p.Direction() == LeftToRight
}

func (p *Paragraph) Direction() (out Direction) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Paragraph).Direction called on nil"))
	}
	return p.o.Direction()
}

func (p *Paragraph) RunAt(pos int32) (out Run) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Paragraph).RunAt called on nil"))
	}
	var c int32 = 0
	_ = c
	var runNumber int32 = 0
	_ = runNumber
	for __moxie_i, r := range p.o.runes {
		_ = __moxie_i
		_ = r
		var i int32 = int32(__moxie_i)
		_ = i
		c += int32(len(r))
		if pos < c {
			runNumber = i
		}
	}
	return p.o.Run(runNumber)
}

func calculateOrdering(levels []level, runes []rune) (out Ordering) {
	var curDir Direction
	_ = curDir
	prevDir := Neutral
	_ = prevDir
	var prevI int32 = 0
	_ = prevI
	o := Ordering{}
	_ = o

	for __moxie_i, lvl := range levels {
		_ = __moxie_i
		_ = lvl
		var i int32 = int32(__moxie_i)
		_ = i
		if lvl%2 == 0 {
			curDir = LeftToRight
		} else {
			curDir = RightToLeft
		}
		if curDir != prevDir {
			if i > 0 {
				o.runes = moxierun.Push(o.runes, moxierun.Reslice(runes, int32(prevI), int32(i)))
				o.directions = moxierun.Push(o.directions, prevDir)
				o.startpos = moxierun.Push(o.startpos, prevI)
			}
			prevI = i
			prevDir = curDir
		}
	}
	o.runes = moxierun.Push(o.runes, moxierun.Reslice(runes, int32(prevI), int32(len(runes))))
	o.directions = moxierun.Push(o.directions, prevDir)
	o.startpos = moxierun.Push(o.startpos, prevI)
	return o
}

func (p *Paragraph) Order() (out Ordering, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Paragraph).Order called on nil"))
	}
	if int32(len(p.types)) == 0 {
		return moxierun.Clone(Ordering{}), nil
	}
	for _, fn := range p.opts {
		_ = fn
		fn.applyTo(&p.options)
	}
	lvl := level(-1)
	_ = lvl
	if p.options.defaultDirection == RightToLeft {
		lvl = 1
	}
	para, err := newParagraph(p.types, p.pairTypes, p.pairValues, lvl)
	_ = para
	_ = err
	if err != nil {
		return moxierun.Clone(Ordering{}), err
	}
	levels := para.getLevels([]int32{int32(len(p.types))})
	_ = levels
	p.o = calculateOrdering(levels, p.runes)
	return moxierun.Clone(p.o), nil
}

func (p *Paragraph) Line(start int32, end int32) (out Ordering, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Paragraph).Line called on nil"))
	}
	lineTypes := moxierun.Reslice(p.types, int32(start), int32(end))
	_ = lineTypes
	para, err := newParagraph(lineTypes, moxierun.Reslice(p.pairTypes, int32(start), int32(end)), moxierun.Reslice(p.pairValues, int32(start), int32(end)), -1)
	_ = para
	_ = err
	if err != nil {
		return moxierun.Clone(Ordering{}), err
	}
	levels := para.getLevels([]int32{int32(len(lineTypes))})
	_ = levels
	o := calculateOrdering(levels, moxierun.Reslice(p.runes, int32(start), int32(end)))
	_ = o
	return moxierun.Clone(o), nil
}

type Ordering struct {
	runes      [][]rune
	directions []Direction
	startpos   []int32
}

func (o *Ordering) Direction() (out Direction) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Ordering).Direction called on nil"))
	}
	return o.directions[0]
}

func (o *Ordering) NumRuns() (out int32) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Ordering).NumRuns called on nil"))
	}
	return int32(len(o.runes))
}

func (o *Ordering) Run(i int32) (out Run) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Ordering).Run called on nil"))
	}
	r := Run{runes: o.runes[i], direction: o.directions[i], startpos: o.startpos[i]}
	_ = r
	return r
}

type Run struct {
	runes     []rune
	direction Direction
	startpos  int32
}

func (r Run) String() (out string) { return string(r.runes) }

func (r *Run) Bytes() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Run).Bytes called on nil"))
	}
	return []byte([]byte(r.String()))
}

func (r *Run) Direction() (out Direction) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Run).Direction called on nil"))
	}
	return r.direction
}

func (r *Run) Pos() (start int32, end int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Run).Pos called on nil"))
	}
	return r.startpos, r.startpos + int32(len(r.runes)) - 1
}

func AppendReverse(out []byte, in []byte) (res []byte) {
	ret := make([]byte, int32(len(in))+int32(len(out)))
	_ = ret
	copy(ret, out)
	inRunes := bytes.Runes(in)
	_ = inRunes
	for __moxie_i, r := range inRunes {
		_ = __moxie_i
		_ = r
		var i int32 = int32(__moxie_i)
		_ = i
		prop, _ := LookupRune(r)
		_ = prop
		if prop.IsBracket() {
			inRunes[i] = prop.reverseBracket(r)
		}
	}
	for i, j := int32(0), int32(int32(len(inRunes))-1); i < j; i, j = i+1, j-1 {
		inRunes[i], inRunes[j] = inRunes[j], inRunes[i]
	}
	mxutil.CopyAt(ret, int32(len(out)), []byte(string(inRunes)))
	return []byte(ret)
}

func ReverseString(s []byte) (out []byte) {
	input := moxierun.Runify(s)
	_ = input
	var li int32 = int32(len(input))
	_ = li
	ret := make([]rune, li)
	_ = ret
	for __moxie_i, r := range input {
		_ = __moxie_i
		_ = r
		var i int32 = int32(__moxie_i)
		_ = i
		prop, _ := LookupRune(r)
		_ = prop
		if prop.IsBracket() {
			ret[li-i-1] = prop.reverseBracket(r)
		} else {
			ret[li-i-1] = r
		}
	}
	return []byte(string(ret))
}

//mxtogo:generated stringer
func (v options) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v optionDefaultDirection) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Paragraph) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Ordering) String() string {
	return string(moxierun.Render(v))
}
