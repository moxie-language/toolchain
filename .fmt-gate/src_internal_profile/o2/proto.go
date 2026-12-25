package profile

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type buffer struct {
	field int32
	typ   int32
	u64   uint64
	data  []byte
	tmp   []byte
}

type decoder func(*buffer, message) error

type message interface {
	decoder() []decoder
	encode(*buffer)
}

func marshal(m message) (out []byte) {
	b := buffer{tmp: make([]byte, 16)}
	_ = b
	m.encode(&b)
	return []byte(b.data)
}

func encodeVarint(b *buffer, x uint64) {
	for x >= 128 {
		b.data = moxierun.Push(b.data, byte(x)|0x80)
		x >>= 7
	}
	b.data = moxierun.Push(b.data, byte(x))
}

func encodeLength(b *buffer, tag int32, n int32) {
	encodeVarint(b, uint64(tag)<<3|2)
	encodeVarint(b, uint64(n))
}

func encodeUint64(b *buffer, tag int32, x uint64) {

	encodeVarint(b, uint64(tag)<<3|0)
	encodeVarint(b, x)
}

func encodeUint64s(b *buffer, tag int32, x []uint64) {
	if int32(len(x)) > 2 {
		var n1 int32 = int32(len(b.data))
		_ = n1
		for _, u := range x {
			_ = u
			encodeVarint(b, u)
		}
		var n2 int32 = int32(len(b.data))
		_ = n2
		encodeLength(b, tag, n2-n1)
		var n3 int32 = int32(len(b.data))
		_ = n3
		copy(b.tmp, moxierun.Reslice(b.data, int32(n2), int32(n3)))
		mxutil.CopyAt(b.data, n1+(n3-n2), moxierun.Reslice(b.data, int32(n1), int32(n2)))
		mxutil.CopyAt(b.data, n1, moxierun.Reslice(b.tmp, int32(0), int32(n3-n2)))
		return
	}
	for _, u := range x {
		_ = u
		encodeUint64(b, tag, u)
	}
}

func encodeUint64Opt(b *buffer, tag int32, x uint64) {
	if x == 0 {
		return
	}
	encodeUint64(b, tag, x)
}

func encodeInt64(b *buffer, tag int32, x int64) {
	u := uint64(x)
	_ = u
	encodeUint64(b, tag, u)
}

func encodeInt64Opt(b *buffer, tag int32, x int64) {
	if x == 0 {
		return
	}
	encodeInt64(b, tag, x)
}

func encodeInt64s(b *buffer, tag int32, x []int64) {
	if int32(len(x)) > 2 {
		var n1 int32 = int32(len(b.data))
		_ = n1
		for _, u := range x {
			_ = u
			encodeVarint(b, uint64(u))
		}
		var n2 int32 = int32(len(b.data))
		_ = n2
		encodeLength(b, tag, n2-n1)
		var n3 int32 = int32(len(b.data))
		_ = n3
		copy(b.tmp, moxierun.Reslice(b.data, int32(n2), int32(n3)))
		mxutil.CopyAt(b.data, n1+(n3-n2), moxierun.Reslice(b.data, int32(n1), int32(n2)))
		mxutil.CopyAt(b.data, n1, moxierun.Reslice(b.tmp, int32(0), int32(n3-n2)))
		return
	}
	for _, u := range x {
		_ = u
		encodeInt64(b, tag, u)
	}
}

func encodeString(b *buffer, tag int32, x []byte) {
	encodeLength(b, tag, int32(len(x)))
	b.data = moxierun.Push(b.data, x...)
}

func encodeStrings(b *buffer, tag int32, x [][]byte) {
	for _, s := range x {
		_ = s
		encodeString(b, tag, s)
	}
}

func encodeBool(b *buffer, tag int32, x bool) {
	if x {
		encodeUint64(b, tag, 1)
	} else {
		encodeUint64(b, tag, 0)
	}
}

func encodeBoolOpt(b *buffer, tag int32, x bool) {
	if !x {
		return
	}
	encodeBool(b, tag, x)
}

func encodeMessage(b *buffer, tag int32, m message) {
	var n1 int32 = int32(len(b.data))
	_ = n1
	m.encode(b)
	var n2 int32 = int32(len(b.data))
	_ = n2
	encodeLength(b, tag, n2-n1)
	var n3 int32 = int32(len(b.data))
	_ = n3
	copy(b.tmp, moxierun.Reslice(b.data, int32(n2), int32(n3)))
	mxutil.CopyAt(b.data, n1+(n3-n2), moxierun.Reslice(b.data, int32(n1), int32(n2)))
	mxutil.CopyAt(b.data, n1, moxierun.Reslice(b.tmp, int32(0), int32(n3-n2)))
}

func unmarshal(data []byte, m message) (err error) {
	b := buffer{data: data, typ: 2, tmp: make([]byte, 16)}
	_ = b
	return decodeMessage(&b, m)
}

func le64(p []byte) (v uint64) {
	return uint64(p[0]) | uint64(p[1])<<8 | uint64(p[2])<<16 | uint64(p[3])<<24 | uint64(p[4])<<32 | uint64(p[5])<<40 | uint64(p[6])<<48 | uint64(p[7])<<56
}

func le32(p []byte) (v uint32) {
	return uint32(p[0]) | uint32(p[1])<<8 | uint32(p[2])<<16 | uint32(p[3])<<24
}

func decodeVarint(data []byte) (v uint64, rest []byte, rerr error) {
	var i int32
	_ = i
	var u uint64
	_ = u
	for i = 0; ; i++ {
		if i >= 10 || i >= int32(len(data)) {
			return 0, nil, errors.New(moxierun.Lit("bad varint"))
		}
		u |= uint64(data[i]&0x7F) << uint32(7*i)
		if data[i]&0x80 == 0 {
			return u, []byte(moxierun.Reslice(data, int32(i+1), int32(len(data)))), nil
		}
	}
	panic("moxie: unreachable")
}

func decodeField(b *buffer, data []byte) (out []byte, rerr error) {
	x, data, err := decodeVarint(data)
	_ = x
	_ = data
	_ = err
	if err != nil {
		return nil, err
	}
	b.field = int32(x >> 3)
	b.typ = int32(x & 7)
	b.data = nil
	b.u64 = 0
	switch b.typ {
	case 0:
		b.u64, data, err = decodeVarint(data)
		if err != nil {
			return nil, err
		}
	case 1:
		if int32(len(data)) < 8 {
			return nil, errors.New(moxierun.Lit("not enough data"))
		}
		b.u64 = le64(moxierun.Reslice(data, int32(0), int32(8)))
		data = moxierun.Reslice(data, int32(8), int32(len(data)))
	case 2:
		var n uint64
		n, data, err = decodeVarint(data)
		if err != nil {
			return nil, err
		}
		if n > uint64(int32(len(data))) {
			return nil, errors.New(moxierun.Lit("too much data"))
		}
		b.data = moxierun.Reslice(data, int32(0), int32(n))
		data = moxierun.Reslice(data, int32(n), int32(len(data)))
	case 5:
		if int32(len(data)) < 4 {
			return nil, errors.New(moxierun.Lit("not enough data"))
		}
		b.u64 = uint64(le32(moxierun.Reslice(data, int32(0), int32(4))))
		data = moxierun.Reslice(data, int32(4), int32(len(data)))
	default:
		return nil, fmt.Errorf(moxierun.Lit("unknown wire type: %d"), b.typ)
	}
	return []byte(data), nil
}

func checkType(b *buffer, typ int32) (rerr error) {
	if b.typ != typ {
		return errors.New(moxierun.Lit("type mismatch"))
	}
	return nil
}

func decodeMessage(b *buffer, m message) (rerr error) {
	if err := checkType(b, 2); err != nil {
		return err
	}
	dec := m.decoder()
	_ = dec
	data := b.data
	_ = data
	for int32(len(data)) > 0 {

		var err error
		_ = err
		data, err = decodeField(b, data)
		if err != nil {
			return err
		}
		if b.field >= int32(len(dec)) || dec[b.field] == nil {
			continue
		}
		if cerr := dec[b.field](b, m); cerr != nil {
			return cerr
		}
	}
	return nil
}

func decodeInt64(b *buffer, x *int64) (rerr error) {
	if err := checkType(b, 0); err != nil {
		return err
	}
	*x = int64(b.u64)
	return nil
}

func decodeInt64s(b *buffer, x *[]int64) (rerr error) {
	if b.typ == 2 {

		data := b.data
		_ = data
		for int32(len(data)) > 0 {
			var u uint64
			_ = u
			var err error
			_ = err
			if u, data, err = decodeVarint(data); err != nil {
				return err
			}
			*x = moxierun.Push(*x, int64(u))
		}
		return nil
	}
	var i int64
	_ = i
	if err := decodeInt64(b, &i); err != nil {
		return err
	}
	*x = moxierun.Push(*x, i)
	return nil
}

func decodeUint64(b *buffer, x *uint64) (rerr error) {
	if err := checkType(b, 0); err != nil {
		return err
	}
	*x = b.u64
	return nil
}

func decodeUint64s(b *buffer, x *[]uint64) (rerr error) {
	if b.typ == 2 {
		data := b.data
		_ = data

		for int32(len(data)) > 0 {
			var u uint64
			_ = u
			var err error
			_ = err
			if u, data, err = decodeVarint(data); err != nil {
				return err
			}
			*x = moxierun.Push(*x, u)
		}
		return nil
	}
	var v uint64
	_ = v
	if err := decodeUint64(b, &v); err != nil {
		return err
	}
	*x = moxierun.Push(*x, v)
	return nil
}

func decodeString(b *buffer, x *[]byte) (rerr error) {
	if err := checkType(b, 2); err != nil {
		return err
	}
	*x = []byte(b.data)
	return nil
}

func decodeStrings(b *buffer, x *[][]byte) (rerr error) {
	var s []byte
	_ = s
	if err := decodeString(b, &s); err != nil {
		return err
	}
	*x = moxierun.Push(*x, s)
	return nil
}

func decodeBool(b *buffer, x *bool) (rerr error) {
	if err := checkType(b, 0); err != nil {
		return err
	}
	if int64(b.u64) == 0 {
		*x = false
	} else {
		*x = true
	}
	return nil
}

//mxtogo:generated stringer
func (v buffer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v decoder) String() string {
	return string("func(*buffer, message) error")
}
