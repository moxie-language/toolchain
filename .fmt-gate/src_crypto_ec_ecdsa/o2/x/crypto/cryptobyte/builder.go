package cryptobyte

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type Builder struct {
	err            error
	result         []byte
	fixedSize      bool
	child          *Builder
	offset         int32
	pendingLenLen  int32
	pendingIsASN1  bool
	inContinuation *bool
}

func NewBuilder(buffer []byte) (out *Builder) {
	return &Builder{result: buffer}
}

func NewFixedBuilder(buffer []byte) (out *Builder) {
	return &Builder{result: buffer, fixedSize: true}
}

func (b *Builder) SetError(err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).SetError called on nil"))
	}
	c := b
	_ = c
	for c.child != nil {
		c = c.child
	}
	c.err = err
}

func (b *Builder) Bytes() (out []byte, res error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).Bytes called on nil"))
	}
	if b.err != nil {
		return nil, b.err
	}
	return []byte(moxierun.Reslice(b.result, int32(b.offset), int32(len(b.result)))), nil
}

func (b *Builder) BytesOrPanic() (out []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).BytesOrPanic called on nil"))
	}
	if b.err != nil {
		moxierun.Fatal(b.err.Error())
	}
	return []byte(moxierun.Reslice(b.result, int32(b.offset), int32(len(b.result))))
}

func (b *Builder) AddUint8(v uint8) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddUint8 called on nil"))
	}
	b.add(byte(v))
}

func (b *Builder) AddUint16(v uint16) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddUint16 called on nil"))
	}
	b.add(byte(v>>8), byte(v))
}

func (b *Builder) AddUint24(v uint32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddUint24 called on nil"))
	}
	b.add(byte(v>>16), byte(v>>8), byte(v))
}

func (b *Builder) AddUint32(v uint32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddUint32 called on nil"))
	}
	b.add(byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
}

func (b *Builder) AddUint48(v uint64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddUint48 called on nil"))
	}
	b.add(byte(v>>40), byte(v>>32), byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
}

func (b *Builder) AddUint64(v uint64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddUint64 called on nil"))
	}
	b.add(byte(v>>56), byte(v>>48), byte(v>>40), byte(v>>32), byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
}

func (b *Builder) AddBytes(v []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddBytes called on nil"))
	}
	b.add(v...)
}

type BuilderContinuation func(child *Builder)

type BuildError struct {
	Err error
}

func (b *Builder) AddUint8LengthPrefixed(f BuilderContinuation) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddUint8LengthPrefixed called on nil"))
	}
	b.addLengthPrefixed(1, false, f)
}

func (b *Builder) AddUint16LengthPrefixed(f BuilderContinuation) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddUint16LengthPrefixed called on nil"))
	}
	b.addLengthPrefixed(2, false, f)
}

func (b *Builder) AddUint24LengthPrefixed(f BuilderContinuation) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddUint24LengthPrefixed called on nil"))
	}
	b.addLengthPrefixed(3, false, f)
}

func (b *Builder) AddUint32LengthPrefixed(f BuilderContinuation) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddUint32LengthPrefixed called on nil"))
	}
	b.addLengthPrefixed(4, false, f)
}

func (b *Builder) beginLengthPrefixed(lenLen int32, isASN1 bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).beginLengthPrefixed called on nil"))
	}
	c := b
	_ = c
	for c.child != nil {
		c = c.child
	}
	if c.err != nil {
		return
	}
	var offset int32 = int32(len(c.result))
	_ = offset
	c.add(make([]byte, lenLen)...)
	if c.inContinuation == nil {
		v := false
		_ = v
		c.inContinuation = &v
	}
	c.child = &Builder{result: c.result, fixedSize: c.fixedSize, offset: offset, pendingLenLen: lenLen, pendingIsASN1: isASN1, inContinuation: c.inContinuation}
}

func (b *Builder) BeginUint8LengthPrefixed() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).BeginUint8LengthPrefixed called on nil"))
	}
	b.beginLengthPrefixed(1, false)
}

func (b *Builder) BeginUint16LengthPrefixed() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).BeginUint16LengthPrefixed called on nil"))
	}
	b.beginLengthPrefixed(2, false)
}

func (b *Builder) BeginUint24LengthPrefixed() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).BeginUint24LengthPrefixed called on nil"))
	}
	b.beginLengthPrefixed(3, false)
}

func (b *Builder) BeginUint32LengthPrefixed() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).BeginUint32LengthPrefixed called on nil"))
	}
	b.beginLengthPrefixed(4, false)
}

func (b *Builder) EndLengthPrefixed() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).EndLengthPrefixed called on nil"))
	}
	c := b
	_ = c
	for c.child != nil && c.child.child != nil {
		c = c.child
	}
	if c.child == nil {
		e := b
		_ = e
		for e.child != nil {
			e = e.child
		}
		if e.err != nil {
			return
		}
		moxierun.Fatal(moxierun.Lit("cryptobyte: EndLengthPrefixed without a matching Begin"))
	}
	c.flushChild()
}

func (b *Builder) finishContinuation() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).finishContinuation called on nil"))
	}
	*b.inContinuation = false
}

func (b *Builder) callContinuation(f BuilderContinuation, arg *Builder) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).callContinuation called on nil"))
	}
	if !*b.inContinuation {
		*b.inContinuation = true
		defer b.finishContinuation()
	}
	f(arg)
}

func (b *Builder) addLengthPrefixed(lenLen int32, isASN1 bool, f BuilderContinuation) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).addLengthPrefixed called on nil"))
	}

	if b.err != nil {
		return
	}
	var offset int32 = int32(len(b.result))
	_ = offset
	b.add(make([]byte, lenLen)...)
	if b.inContinuation == nil {
		v := false
		_ = v
		b.inContinuation = &v
	}
	b.child = &Builder{result: b.result, fixedSize: b.fixedSize, offset: offset, pendingLenLen: lenLen, pendingIsASN1: isASN1, inContinuation: b.inContinuation}
	b.callContinuation(f, b.child)
	b.flushChild()
	if b.child != nil {
		moxierun.Fatal(moxierun.Lit("cryptobyte: internal error"))
	}
}

func (b *Builder) flushChild() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).flushChild called on nil"))
	}
	if b.child == nil {
		return
	}
	b.child.flushChild()
	child := b.child
	_ = child
	b.child = nil
	if child.err != nil {
		b.err = child.err
		return
	}
	var length int32 = int32(len(child.result)) - child.pendingLenLen - child.offset
	_ = length
	if length < 0 {
		moxierun.Fatal(moxierun.Lit("cryptobyte: internal error"))
	}
	if child.pendingIsASN1 {

		if child.pendingLenLen != 1 {
			moxierun.Fatal(moxierun.Lit("cryptobyte: internal error"))
		}
		var lenLen, lenByte uint8
		_ = lenLen
		_ = lenByte
		if int64(length) > 0xfffffffe {
			b.err = errors.New(moxierun.Lit("pending ASN.1 child too long"))
			return
		} else if length > 0xffffff {
			lenLen = 5
			lenByte = 0x80 | 4
		} else if length > 0xffff {
			lenLen = 4
			lenByte = 0x80 | 3
		} else if length > 0xff {
			lenLen = 3
			lenByte = 0x80 | 2
		} else if length > 0x7f {
			lenLen = 2
			lenByte = 0x80 | 1
		} else {
			lenLen = 1
			lenByte = uint8(length)
			length = 0
		}

		child.result[child.offset] = lenByte
		extraBytes := int32(lenLen - 1)
		_ = extraBytes
		if extraBytes != 0 {
			child.add(make([]byte, extraBytes)...)
			childStart := child.offset + child.pendingLenLen
			_ = childStart
			mxutil.CopyAt(child.result, childStart+extraBytes, moxierun.Reslice(child.result, int32(childStart), int32(len(child.result))))
		}
		child.offset++
		child.pendingLenLen = extraBytes
	}
	var l int32 = length
	_ = l
	for i := child.pendingLenLen - 1; i >= 0; i-- {
		child.result[child.offset+i] = uint8(l)
		l >>= 8
	}
	if l != 0 {
		b.err = fmt.Errorf(moxierun.Lit("cryptobyte: pending child length %d exceeds %d-byte length prefix"), length, child.pendingLenLen)
		return
	}
	if b.fixedSize && &b.result[0] != &child.result[0] {
		moxierun.Fatal(moxierun.Lit("cryptobyte: BuilderContinuation reallocated a fixed-size buffer"))
	}
	b.result = child.result
}

func (b *Builder) add(bytes ...byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).add called on nil"))
	}
	c := b
	_ = c
	for c.child != nil {
		c = c.child
	}
	if c.err != nil {
		return
	}
	if int32(len(c.result))+int32(len(bytes)) < int32(len(bytes)) {
		c.err = errors.New(moxierun.Lit("cryptobyte: length overflow"))
	}
	if c.fixedSize && int32(len(c.result))+int32(len(bytes)) > int32(cap(c.result)) {
		c.err = errors.New(moxierun.Lit("cryptobyte: Builder is exceeding its fixed-size buffer"))
		return
	}
	c.result = moxierun.Push(c.result, bytes...)
}

func (b *Builder) Unwrite(n int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).Unwrite called on nil"))
	}
	if b.err != nil {
		return
	}
	if b.child != nil {
		moxierun.Fatal(moxierun.Lit("cryptobyte: attempted unwrite while child is pending"))
	}
	var length int32 = int32(len(b.result)) - b.pendingLenLen - b.offset
	_ = length
	if length < 0 {
		moxierun.Fatal(moxierun.Lit("cryptobyte: internal error"))
	}
	if n < 0 {
		moxierun.Fatal(moxierun.Lit("cryptobyte: attempted to unwrite negative number of bytes"))
	}
	if n > length {
		moxierun.Fatal(moxierun.Lit("cryptobyte: attempted to unwrite more than was written"))
	}
	b.result = moxierun.Resize(b.result, int32(len(b.result))-n)
}

type MarshalingValue interface {
	Marshal(b *Builder) error
}

func (b *Builder) AddValue(v MarshalingValue) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddValue called on nil"))
	}
	err := v.Marshal(b)
	_ = err
	if err != nil {
		b.err = err
	}
}

//mxtogo:generated stringer
func (v Builder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v BuilderContinuation) String() string {
	return string("func(child *Builder)")
}

//mxtogo:generated stringer
func (v BuildError) String() string {
	return string(moxierun.Render(v))
}
