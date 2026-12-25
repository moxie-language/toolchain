package hpack

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
)

type DecodingError struct {
	Err error
}

func (de DecodingError) Error() (out string) {
	return string(fmt.Sprintf(moxierun.Lit("decoding error: %v"), de.Err))
}

func (de DecodingError) String() (out string) { return string(de.Error()) }

type InvalidIndexError int32

func (e InvalidIndexError) Error() (out string) {
	return string(fmt.Sprintf(moxierun.Lit("invalid indexed representation index %d"), int32(e)))
}

func (e InvalidIndexError) String() (out string) { return string(e.Error()) }

type HeaderField struct {
	Name      []byte
	Value     []byte
	Sensitive bool
}

func (hf *HeaderField) IsPseudo() (out bool) {
	if hf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*HeaderField).IsPseudo called on nil"))
	}
	return int32(len(hf.Name)) != 0 && hf.Name[0] == ':'
}

func (hf HeaderField) String() (out string) {
	var suffix []byte
	_ = suffix
	if hf.Sensitive {
		suffix = moxierun.Lit(" (sensitive)")
	}
	return string(fmt.Sprintf(moxierun.Lit("header field %q = %q%s"), hf.Name, hf.Value, suffix))
}

func (hf *HeaderField) Size() (out uint32) {
	if hf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*HeaderField).Size called on nil"))
	}

	return uint32(int32(len(hf.Name)) + int32(len(hf.Value)) + 32)
}

type Decoder struct {
	dynTab      dynamicTable
	emit        FieldSink
	emitEnabled bool
	maxStrLen   int32
	buf         []byte
	saveBuf     bytes.Buffer
	firstField  bool
}

type FieldSink interface {
	EmitField(f HeaderField)
}

type DiscardFields struct {
}

func (x DiscardFields) EmitField(f HeaderField) {
}

type fieldCollector struct {
	fields []HeaderField
}

func (c *fieldCollector) EmitField(f HeaderField) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*fieldCollector).EmitField called on nil"))
	}
	c.fields = moxierun.Push(c.fields, f)
}

func NewDecoder(maxDynamicTableSize uint32, sink FieldSink) (out *Decoder) {
	d := &Decoder{emit: sink, emitEnabled: true, firstField: true}
	_ = d
	d.dynTab.table.init()
	d.dynTab.allowedMaxSize = maxDynamicTableSize
	d.dynTab.setMaxSize(maxDynamicTableSize)
	return d
}

var ErrStringLength error

func (d *Decoder) SetMaxStringLength(n int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).SetMaxStringLength called on nil"))
	}
	d.maxStrLen = n
}

func (d *Decoder) SetEmitFunc(sink FieldSink) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).SetEmitFunc called on nil"))
	}
	d.emit = sink
}

func (d *Decoder) SetEmitEnabled(v bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).SetEmitEnabled called on nil"))
	}
	d.emitEnabled = v
}

func (d *Decoder) EmitEnabled() (out bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).EmitEnabled called on nil"))
	}
	return d.emitEnabled
}

func (d *Decoder) SetMaxDynamicTableSize(v uint32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).SetMaxDynamicTableSize called on nil"))
	}
	d.dynTab.setMaxSize(v)
}

func (d *Decoder) SetAllowedMaxDynamicTableSize(v uint32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).SetAllowedMaxDynamicTableSize called on nil"))
	}
	d.dynTab.allowedMaxSize = v
}

type dynamicTable struct {
	table          headerFieldTable
	size           uint32
	maxSize        uint32
	allowedMaxSize uint32
}

func (dt *dynamicTable) setMaxSize(v uint32) {
	if dt == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*dynamicTable).setMaxSize called on nil"))
	}
	dt.maxSize = v
	dt.evict()
}

func (dt *dynamicTable) add(f HeaderField) {
	if dt == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*dynamicTable).add called on nil"))
	}
	dt.table.addEntry(f)
	dt.size += f.Size()
	dt.evict()
}

func (dt *dynamicTable) evict() {
	if dt == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*dynamicTable).evict called on nil"))
	}
	var n int32
	_ = n
	for dt.size > dt.maxSize && n < dt.table.len() {
		dt.size -= dt.table.ents[n].Size()
		n++
	}
	dt.table.evictOldest(n)
}

func (d *Decoder) maxTableIndex() (out int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).maxTableIndex called on nil"))
	}

	return d.dynTab.table.len() + func() int32 {
		__moxie_recv := initStaticTable()
		_ = __moxie_recv
		return __moxie_recv.len()
	}()
}

func (d *Decoder) at(i uint64) (hf HeaderField, ok bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).at called on nil"))
	}

	if i == 0 {
		return hf, ok
	}
	st := initStaticTable()
	_ = st
	if i <= uint64(st.len()) {
		return moxierun.Clone(st.ents[i-1]), true
	}
	if i > uint64(d.maxTableIndex()) {
		return hf, ok
	}

	dt := d.dynTab.table
	_ = dt
	return moxierun.Clone(dt.ents[dt.len()-(int32(i)-st.len())]), true
}

func (d *Decoder) DecodeFull(p []byte) (rf []HeaderField, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).DecodeFull called on nil"))
	}
	saveFunc := d.emit
	_ = saveFunc
	collector := &fieldCollector{}
	_ = collector
	d.emit = collector
	if _, err := d.Write(p); err != nil {
		d.emit = saveFunc
		return nil, err
	}
	if err := d.Close(); err != nil {
		d.emit = saveFunc
		return nil, err
	}
	d.emit = saveFunc
	return moxierun.Clone(collector.fields), nil
}

func (d *Decoder) Close() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).Close called on nil"))
	}
	if d.saveBuf.Len() > 0 {
		d.saveBuf.Reset()
		return func() error {
			__moxie_iface := DecodingError{errors.New(moxierun.Lit("truncated headers"))}
			return &__moxie_iface
		}()
	}
	d.firstField = true
	return nil
}

func (d *Decoder) Write(p []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).Write called on nil"))
	}
	if int32(len(p)) == 0 {

		return n, err
	}

	if d.saveBuf.Len() == 0 {
		d.buf = p
	} else {
		d.saveBuf.Write(p)
		d.buf = d.saveBuf.Bytes()
		d.saveBuf.Reset()
	}
	for int32(len(d.buf)) > 0 {
		err = d.parseHeaderFieldRepr()
		if err == errNeedMore {

			var varIntOverhead int32 = 8
			_ = varIntOverhead
			if d.maxStrLen != 0 && int64(int32(len(d.buf))) > 2*(int64(d.maxStrLen)+int64(varIntOverhead)) {
				return 0, ErrStringLength
			}
			d.saveBuf.Write(d.buf)
			return int32(len(p)), nil
		}
		d.firstField = false
		if err != nil {
			break
		}
	}
	return int32(len(p)), err
}

var errNeedMore error

type indexType int32

const (
	indexedTrue  indexType = 0
	indexedFalse           = indexType(1)
	indexedNever           = indexType(2)
)

func (v indexType) indexed() (out bool) { return v == indexedTrue }

func (v indexType) sensitive() (out bool) { return v == indexedNever }

func (d *Decoder) parseHeaderFieldRepr() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).parseHeaderFieldRepr called on nil"))
	}
	b := d.buf[0]
	_ = b
	switch {
	case b&128 != 0:

		return d.parseFieldIndexed()
	case b&192 == 64:

		return d.parseFieldLiteral(6, indexedTrue)
	case b&240 == 0:

		return d.parseFieldLiteral(4, indexedFalse)
	case b&240 == 16:

		return d.parseFieldLiteral(4, indexedNever)
	case b&224 == 32:

		return d.parseDynamicTableSizeUpdate()
	}
	return func() error {
		__moxie_iface := DecodingError{errors.New(moxierun.Lit("invalid encoding"))}
		return &__moxie_iface
	}()
}

func (d *Decoder) parseFieldIndexed() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).parseFieldIndexed called on nil"))
	}
	buf := d.buf
	_ = buf
	idx, buf, err := readVarInt(7, buf)
	_ = idx
	_ = buf
	_ = err
	if err != nil {
		return err
	}
	hf, ok := d.at(idx)
	_ = hf
	_ = ok
	if !ok {
		return func() error {
			__moxie_iface := DecodingError{InvalidIndexError(idx)}
			return &__moxie_iface
		}()
	}
	d.buf = buf
	return d.callEmit(HeaderField{Name: hf.Name, Value: hf.Value})
}

func (d *Decoder) parseFieldLiteral(n uint8, it indexType) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).parseFieldLiteral called on nil"))
	}
	buf := d.buf
	_ = buf
	nameIdx, buf, err := readVarInt(n, buf)
	_ = nameIdx
	_ = buf
	_ = err
	if err != nil {
		return err
	}
	var hf HeaderField
	_ = hf
	wantStr := d.emitEnabled || it.indexed()
	_ = wantStr
	var undecodedName undecodedString
	_ = undecodedName
	if nameIdx > 0 {
		ihf, ok := d.at(nameIdx)
		_ = ihf
		_ = ok
		if !ok {
			return func() error {
				__moxie_iface := DecodingError{InvalidIndexError(nameIdx)}
				return &__moxie_iface
			}()
		}
		hf.Name = ihf.Name
	} else {
		undecodedName, buf, err = d.readString(buf)
		if err != nil {
			return err
		}
	}
	undecodedValue, buf, err := d.readString(buf)
	_ = undecodedValue
	_ = buf
	_ = err
	if err != nil {
		return err
	}
	if wantStr {
		if nameIdx <= 0 {
			hf.Name, err = d.decodeString(undecodedName)
			if err != nil {
				return err
			}
		}
		hf.Value, err = d.decodeString(undecodedValue)
		if err != nil {
			return err
		}
	}
	d.buf = buf
	if it.indexed() {
		d.dynTab.add(hf)
	}
	hf.Sensitive = it.sensitive()
	return d.callEmit(hf)
}

func (d *Decoder) callEmit(hf HeaderField) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).callEmit called on nil"))
	}
	if d.maxStrLen != 0 {
		if int32(len(hf.Name)) > d.maxStrLen || int32(len(hf.Value)) > d.maxStrLen {
			return ErrStringLength
		}
	}
	if d.emitEnabled {
		d.emit.EmitField(hf)
	}
	return nil
}

func (d *Decoder) parseDynamicTableSizeUpdate() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).parseDynamicTableSizeUpdate called on nil"))
	}

	if !d.firstField && d.dynTab.size > 0 {
		return func() error {
			__moxie_iface := DecodingError{errors.New(moxierun.Lit("dynamic table size update MUST occur at the beginning of a header block"))}
			return &__moxie_iface
		}()
	}
	buf := d.buf
	_ = buf
	size, buf, err := readVarInt(5, buf)
	_ = size
	_ = buf
	_ = err
	if err != nil {
		return err
	}
	if size > uint64(d.dynTab.allowedMaxSize) {
		return func() error {
			__moxie_iface := DecodingError{errors.New(moxierun.Lit("dynamic table size update too large"))}
			return &__moxie_iface
		}()
	}
	d.dynTab.setMaxSize(uint32(size))
	d.buf = buf
	return nil
}

func _errVarintOverflow() (out DecodingError) {
	return DecodingError{errors.New(moxierun.Lit("varint integer overflow"))}
}

func readVarInt(n byte, p []byte) (i uint64, remain []byte, err error) {
	if n < 1 || n > 8 {
		moxierun.Fatal(moxierun.Lit("bad n"))
	}
	if int32(len(p)) == 0 {
		return 0, []byte(p), errNeedMore
	}
	i = uint64(p[0])
	if n < 8 {
		i &= (1 << uint64(n)) - 1
	}
	if i < (1<<uint64(n))-1 {
		return i, []byte(moxierun.Reslice(p, int32(1), int32(len(p)))), nil
	}
	origP := p
	_ = origP
	p = moxierun.Reslice(p, int32(1), int32(len(p)))
	var m uint64
	_ = m
	for int32(len(p)) > 0 {
		b := p[0]
		_ = b
		p = moxierun.Reslice(p, int32(1), int32(len(p)))
		i += uint64(b&127) << m
		if b&128 == 0 {
			return i, []byte(p), nil
		}
		m += 7
		if m >= 63 {

			return 0, []byte(origP), func() error {
				__moxie_iface := _errVarintOverflow()
				return &__moxie_iface
			}()
		}
	}
	return 0, []byte(origP), errNeedMore
}

func (d *Decoder) readString(p []byte) (u undecodedString, remain []byte, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).readString called on nil"))
	}
	if int32(len(p)) == 0 {
		return moxierun.Clone(u), []byte(p), errNeedMore
	}
	isHuff := p[0]&128 != 0
	_ = isHuff
	strLen, p, err := readVarInt(7, p)
	_ = strLen
	_ = p
	_ = err
	if err != nil {
		return moxierun.Clone(u), []byte(p), err
	}
	if d.maxStrLen != 0 && strLen > uint64(d.maxStrLen) {

		return moxierun.Clone(u), nil, ErrStringLength
	}
	if uint64(int32(len(p))) < strLen {
		return moxierun.Clone(u), []byte(p), errNeedMore
	}
	u.isHuff = isHuff
	u.b = moxierun.Reslice(p, int32(0), int32(strLen))
	return moxierun.Clone(u), []byte(moxierun.Reslice(p, int32(strLen), int32(len(p)))), nil
}

type undecodedString struct {
	isHuff bool
	b      []byte
}

func (d *Decoder) decodeString(u undecodedString) (out []byte, res error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Decoder).decodeString called on nil"))
	}
	if !u.isHuff {
		return []byte([]byte(u.b)), nil
	}
	buf := &bytes.Buffer{}
	_ = buf
	var s []byte
	_ = s
	err := huffmanDecode(buf, d.maxStrLen, u.b)
	_ = err
	if err == nil {
		s = []byte(buf.String())
	}
	return []byte(s), err
}

func init() {
	huffmanCodesTbl = []uint32{0x1ff8, 0x7fffd8, 0xfffffe2, 0xfffffe3, 0xfffffe4, 0xfffffe5, 0xfffffe6, 0xfffffe7, 0xfffffe8, 0xffffea, 0x3ffffffc, 0xfffffe9, 0xfffffea, 0x3ffffffd, 0xfffffeb, 0xfffffec, 0xfffffed, 0xfffffee, 0xfffffef, 0xffffff0, 0xffffff1, 0xffffff2, 0x3ffffffe, 0xffffff3, 0xffffff4, 0xffffff5, 0xffffff6, 0xffffff7, 0xffffff8, 0xffffff9, 0xffffffa, 0xffffffb, 0x14, 0x3f8, 0x3f9, 0xffa, 0x1ff9, 0x15, 0xf8, 0x7fa, 0x3fa, 0x3fb, 0xf9, 0x7fb, 0xfa, 0x16, 0x17, 0x18, 0x0, 0x1, 0x2, 0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x1f, 0x5c, 0xfb, 0x7ffc, 0x20, 0xffb, 0x3fc, 0x1ffa, 0x21, 0x5d, 0x5e, 0x5f, 0x60, 0x61, 0x62, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6a, 0x6b, 0x6c, 0x6d, 0x6e, 0x6f, 0x70, 0x71, 0x72, 0xfc, 0x73, 0xfd, 0x1ffb, 0x7fff0, 0x1ffc, 0x3ffc, 0x22, 0x7ffd, 0x3, 0x23, 0x4, 0x24, 0x5, 0x25, 0x26, 0x27, 0x6, 0x74, 0x75, 0x28, 0x29, 0x2a, 0x7, 0x2b, 0x76, 0x2c, 0x8, 0x9, 0x2d, 0x77, 0x78, 0x79, 0x7a, 0x7b, 0x7ffe, 0x7fc, 0x3ffd, 0x1ffd, 0xffffffc, 0xfffe6, 0x3fffd2, 0xfffe7, 0xfffe8, 0x3fffd3, 0x3fffd4, 0x3fffd5, 0x7fffd9, 0x3fffd6, 0x7fffda, 0x7fffdb, 0x7fffdc, 0x7fffdd, 0x7fffde, 0xffffeb, 0x7fffdf, 0xffffec, 0xffffed, 0x3fffd7, 0x7fffe0, 0xffffee, 0x7fffe1, 0x7fffe2, 0x7fffe3, 0x7fffe4, 0x1fffdc, 0x3fffd8, 0x7fffe5, 0x3fffd9, 0x7fffe6, 0x7fffe7, 0xffffef, 0x3fffda, 0x1fffdd, 0xfffe9, 0x3fffdb, 0x3fffdc, 0x7fffe8, 0x7fffe9, 0x1fffde, 0x7fffea, 0x3fffdd, 0x3fffde, 0xfffff0, 0x1fffdf, 0x3fffdf, 0x7fffeb, 0x7fffec, 0x1fffe0, 0x1fffe1, 0x3fffe0, 0x1fffe2, 0x7fffed, 0x3fffe1, 0x7fffee, 0x7fffef, 0xfffea, 0x3fffe2, 0x3fffe3, 0x3fffe4, 0x7ffff0, 0x3fffe5, 0x3fffe6, 0x7ffff1, 0x3ffffe0, 0x3ffffe1, 0xfffeb, 0x7fff1, 0x3fffe7, 0x7ffff2, 0x3fffe8, 0x1ffffec, 0x3ffffe2, 0x3ffffe3, 0x3ffffe4, 0x7ffffde, 0x7ffffdf, 0x3ffffe5, 0xfffff1, 0x1ffffed, 0x7fff2, 0x1fffe3, 0x3ffffe6, 0x7ffffe0, 0x7ffffe1, 0x3ffffe7, 0x7ffffe2, 0xfffff2, 0x1fffe4, 0x1fffe5, 0x3ffffe8, 0x3ffffe9, 0xffffffd, 0x7ffffe3, 0x7ffffe4, 0x7ffffe5, 0xfffec, 0xfffff3, 0xfffed, 0x1fffe6, 0x3fffe9, 0x1fffe7, 0x1fffe8, 0x7ffff3, 0x3fffea, 0x3fffeb, 0x1ffffee, 0x1ffffef, 0xfffff4, 0xfffff5, 0x3ffffea, 0x7ffff4, 0x3ffffeb, 0x7ffffe6, 0x3ffffec, 0x3ffffed, 0x7ffffe7, 0x7ffffe8, 0x7ffffe9, 0x7ffffea, 0x7ffffeb, 0xffffffe, 0x7ffffec, 0x7ffffed, 0x7ffffee, 0x7ffffef, 0x7fffff0, 0x3ffffee}
	huffmanCodeLenTbl = []uint8{13, 23, 28, 28, 28, 28, 28, 28, 28, 24, 30, 28, 28, 30, 28, 28, 28, 28, 28, 28, 28, 28, 30, 28, 28, 28, 28, 28, 28, 28, 28, 28, 6, 10, 10, 12, 13, 6, 8, 11, 10, 10, 8, 11, 8, 6, 6, 6, 5, 5, 5, 6, 6, 6, 6, 6, 6, 6, 7, 8, 15, 6, 12, 10, 13, 6, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 8, 7, 8, 13, 19, 13, 14, 6, 15, 5, 6, 5, 6, 5, 6, 6, 6, 5, 7, 7, 6, 6, 6, 5, 6, 7, 6, 5, 5, 6, 7, 7, 7, 7, 7, 15, 11, 14, 13, 28, 20, 22, 20, 20, 22, 22, 22, 23, 22, 23, 23, 23, 23, 23, 24, 23, 24, 24, 22, 23, 24, 23, 23, 23, 23, 21, 22, 23, 22, 23, 23, 24, 22, 21, 20, 22, 22, 23, 23, 21, 23, 22, 22, 24, 21, 22, 23, 23, 21, 21, 22, 21, 23, 22, 23, 23, 20, 22, 22, 22, 23, 22, 22, 23, 26, 26, 20, 19, 22, 23, 22, 25, 26, 26, 26, 27, 27, 26, 24, 25, 19, 21, 26, 27, 27, 26, 27, 24, 21, 21, 26, 26, 28, 27, 27, 27, 20, 24, 20, 21, 22, 21, 21, 23, 22, 22, 25, 25, 24, 24, 26, 23, 26, 27, 26, 26, 27, 27, 27, 27, 27, 28, 27, 27, 27, 27, 27, 26}
	ErrStringLength = errors.New(moxierun.Lit("hpack: string too long"))
	errNeedMore = errors.New(moxierun.Lit("need more data"))
	ErrInvalidHuffman = errors.New(moxierun.Lit("hpack: invalid Huffman-encoded data"))
}

//mxtogo:generated stringer
func (v Decoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v DiscardFields) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v fieldCollector) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v dynamicTable) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v undecodedString) String() string {
	return string(moxierun.Render(v))
}
