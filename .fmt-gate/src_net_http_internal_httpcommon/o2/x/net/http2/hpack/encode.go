package hpack

import (
	"moxieout/io"
	"moxieout/moxierun"
)

var uint32Max uint32 = ^uint32(0)

var initialHeaderTableSize uint32 = 4096

type Encoder struct {
	dynTab          dynamicTable
	minSize         uint32
	maxSizeLimit    uint32
	tableSizeUpdate bool
	w               io.Writer
	buf             []byte
}

func NewEncoder(w io.Writer) (out *Encoder) {
	e := &Encoder{minSize: uint32Max, maxSizeLimit: initialHeaderTableSize, tableSizeUpdate: false, w: w}
	_ = e
	e.dynTab.table.init()
	e.dynTab.setMaxSize(initialHeaderTableSize)
	return e
}

func (e *Encoder) WriteField(f HeaderField) (out error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Encoder).WriteField called on nil"))
	}
	e.buf = moxierun.Resize(e.buf, 0)
	if e.tableSizeUpdate {
		e.tableSizeUpdate = false
		if e.minSize < e.dynTab.maxSize {
			e.buf = appendTableSize(e.buf, e.minSize)
		}
		e.minSize = uint32Max
		e.buf = appendTableSize(e.buf, e.dynTab.maxSize)
	}
	idx, nameValueMatch := e.searchTable(f)
	_ = idx
	_ = nameValueMatch
	if nameValueMatch {
		e.buf = appendIndexed(e.buf, idx)
	} else {
		indexing := e.shouldIndex(f)
		_ = indexing
		if indexing {
			e.dynTab.add(f)
		}
		if idx == 0 {
			e.buf = appendNewName(e.buf, f, indexing)
		} else {
			e.buf = appendIndexedName(e.buf, f, idx, indexing)
		}
	}
	n, err := e.w.Write(e.buf)
	_ = n
	_ = err
	if err == nil && n != int32(len(e.buf)) {
		err = io.ErrShortWrite
	}
	return err
}

func (e *Encoder) searchTable(f HeaderField) (i uint64, nameValueMatch bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Encoder).searchTable called on nil"))
	}
	st := initStaticTable()
	_ = st
	i, nameValueMatch = st.search(f)
	if nameValueMatch {
		return i, true
	}
	j, nameValueMatch := e.dynTab.table.search(f)
	_ = j
	_ = nameValueMatch
	if nameValueMatch || (i == 0 && j != 0) {
		return j + uint64(st.len()), nameValueMatch
	}
	return i, false
}

func (e *Encoder) SetMaxDynamicTableSize(v uint32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Encoder).SetMaxDynamicTableSize called on nil"))
	}
	if v > e.maxSizeLimit {
		v = e.maxSizeLimit
	}
	if v < e.minSize {
		e.minSize = v
	}
	e.tableSizeUpdate = true
	e.dynTab.setMaxSize(v)
}

func (e *Encoder) MaxDynamicTableSize() (v uint32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Encoder).MaxDynamicTableSize called on nil"))
	}
	return e.dynTab.maxSize
}

func (e *Encoder) SetMaxDynamicTableSizeLimit(v uint32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Encoder).SetMaxDynamicTableSizeLimit called on nil"))
	}
	e.maxSizeLimit = v
	if e.dynTab.maxSize > v {
		e.tableSizeUpdate = true
		e.dynTab.setMaxSize(v)
	}
}

func (e *Encoder) shouldIndex(f HeaderField) (out bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*Encoder).shouldIndex called on nil"))
	}
	return !f.Sensitive && f.Size() <= e.dynTab.maxSize
}

func appendIndexed(dst []byte, i uint64) (out []byte) {
	var first int32 = int32(len(dst))
	_ = first
	dst = appendVarInt(dst, 7, i)
	dst[first] |= 0x80
	return []byte(dst)
}

func appendNewName(dst []byte, f HeaderField, indexing bool) (out []byte) {
	dst = moxierun.Push(dst, encodeTypeByte(indexing, f.Sensitive))
	dst = appendHpackString(dst, f.Name)
	return []byte(appendHpackString(dst, f.Value))
}

func appendIndexedName(dst []byte, f HeaderField, i uint64, indexing bool) (out []byte) {
	var first int32 = int32(len(dst))
	_ = first
	var n byte
	_ = n
	if indexing {
		n = 6
	} else {
		n = 4
	}
	dst = appendVarInt(dst, n, i)
	dst[first] |= encodeTypeByte(indexing, f.Sensitive)
	return []byte(appendHpackString(dst, f.Value))
}

func appendTableSize(dst []byte, v uint32) (out []byte) {
	var first int32 = int32(len(dst))
	_ = first
	dst = appendVarInt(dst, 5, uint64(v))
	dst[first] |= 0x20
	return []byte(dst)
}

func appendVarInt(dst []byte, n byte, i uint64) (out []byte) {
	k := uint64((1 << n) - 1)
	_ = k
	if i < k {
		return []byte(moxierun.Push(dst, byte(i)))
	}
	dst = moxierun.Push(dst, byte(k))
	i -= k
	for ; i >= 128; i >>= 7 {
		dst = moxierun.Push(dst, byte(0x80|(i&0x7f)))
	}
	return []byte(moxierun.Push(dst, byte(i)))
}

func appendHpackString(dst []byte, s []byte) (out []byte) {
	huffmanLength := HuffmanEncodeLength(s)
	_ = huffmanLength
	if huffmanLength < uint64(int32(len(s))) {
		var first int32 = int32(len(dst))
		_ = first
		dst = appendVarInt(dst, 7, huffmanLength)
		dst = AppendHuffmanString(dst, s)
		dst[first] |= 0x80
	} else {
		dst = appendVarInt(dst, 7, uint64(int32(len(s))))
		dst = moxierun.Push(dst, s...)
	}
	return []byte(dst)
}

func encodeTypeByte(indexing bool, sensitive bool) (out byte) {
	if sensitive {
		return 0x10
	}
	if indexing {
		return 0x40
	}
	return 0
}

//mxtogo:generated stringer
func (v Encoder) String() string {
	return string(moxierun.Render(v))
}
