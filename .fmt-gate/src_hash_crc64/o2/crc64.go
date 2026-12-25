package crc64

import (
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/internal/byteorder"
	"moxieout/moxierun"
)

var Size int32 = 8

var ISO uint64 = 0xD800000000000000

var ECMA uint64 = 0xC96C5795D7870F42

type Table struct {
	words []uint64
}

var slicing8Tables struct {
	ISO  [][]uint64
	ECMA [][]uint64
}

func init() {
	slicing8Tables.ISO = makeSlicingBy8Table(makeTable(ISO))
	slicing8Tables.ECMA = makeSlicingBy8Table(makeTable(ECMA))
}

func MakeTable(poly uint64) (tab *Table) {
	switch poly {
	case ISO:
		return &Table{words: slicing8Tables.ISO[0]}
	case ECMA:
		return &Table{words: slicing8Tables.ECMA[0]}
	default:
		return makeTable(poly)
	}
	panic("moxie: unreachable")
}

func makeTable(poly uint64) (tab *Table) {
	tab = &Table{words: make([]uint64, 256)}
	for i := int32(0); i < 256; i++ {
		crc := uint64(i)
		_ = crc
		for j := int32(0); j < 8; j++ {
			if crc&1 == 1 {
				crc = (crc >> 1) ^ poly
			} else {
				crc >>= 1
			}
		}
		tab.words[i] = crc
	}
	return tab
}

func makeSlicingBy8Table(t *Table) (tab [][]uint64) {
	tab = make([][]uint64, 8)
	for j := int32(0); j < 8; j++ {
		tab[j] = make([]uint64, 256)
	}
	copy(tab[0], t.words)
	for i := int32(0); i < 256; i++ {
		crc := t.words[i]
		_ = crc
		for j := int32(1); j < 8; j++ {
			crc = t.words[crc&0xff] ^ (crc >> 8)
			tab[j][i] = crc
		}
	}
	return tab
}

type digest struct {
	crc uint64
	tab *Table
}

func New(tab *Table) (h hash.Hash64) { return &digest{0, tab} }

func (d *digest) Size() (size int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc64.(*digest).Size called on nil"))
	}
	return Size
}

func (d *digest) BlockSize() (size int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc64.(*digest).BlockSize called on nil"))
	}
	return 1
}

func (d *digest) Reset() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc64.(*digest).Reset called on nil"))
	}
	d.crc = 0
}

var magic = moxierun.Lit("crc\x02")

var marshaledSize int32 = int32(len(magic)) + 8 + 8

func (d *digest) AppendBinary(b []byte) (out []byte, aerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc64.(*digest).AppendBinary called on nil"))
	}
	out = b
	out = moxierun.Push(out, magic...)
	out = byteorder.BEAppendUint64(out, tableSum(d.tab))
	out = byteorder.BEAppendUint64(out, d.crc)
	return []byte(out), nil
}

func (d *digest) MarshalBinary() (out []byte, merr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc64.(*digest).MarshalBinary called on nil"))
	}
	return d.AppendBinary(make([]byte, 0, marshaledSize))
}

func (d *digest) UnmarshalBinary(b []byte) (uerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc64.(*digest).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < int32(len(magic)) || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic)))), magic) {
		return errors.New(moxierun.Lit("hash/crc64: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize {
		return errors.New(moxierun.Lit("hash/crc64: invalid hash state size"))
	}
	if tableSum(d.tab) != byteorder.BEUint64At(b, 4) {
		return errors.New(moxierun.Lit("hash/crc64: tables do not match"))
	}
	d.crc = byteorder.BEUint64At(b, 12)
	return nil
}

func (d *digest) Clone() (cl hash.Cloner, cerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc64.(*digest).Clone called on nil"))
	}
	r := *d
	_ = r
	return &r, nil
}

func update(crc uint64, tab *Table, p []byte) (out uint64) {
	crc = ^crc

	pos := int32(0)
	_ = pos

	for int32(len(p))-pos >= 64 {
		var helperTable [][]uint64
		_ = helperTable
		if moxierun.SliceEqual(tab.words, slicing8Tables.ECMA[0]) {
			helperTable = slicing8Tables.ECMA
		} else if moxierun.SliceEqual(tab.words, slicing8Tables.ISO[0]) {
			helperTable = slicing8Tables.ISO

		} else if int32(len(p))-pos >= 2048 {

			helperTable = makeSlicingBy8Table(tab)
		} else {
			break
		}

		for int32(len(p))-pos > 8 {
			crc ^= byteorder.LEUint64At(p, pos)
			crc = helperTable[7][crc&0xff] ^ helperTable[6][(crc>>8)&0xff] ^ helperTable[5][(crc>>16)&0xff] ^ helperTable[4][(crc>>24)&0xff] ^ helperTable[3][(crc>>32)&0xff] ^ helperTable[2][(crc>>40)&0xff] ^ helperTable[1][(crc>>48)&0xff] ^ helperTable[0][crc>>56]
			pos += 8
		}
	}

	for i := pos; i < int32(len(p)); i++ {
		crc = tab.words[byte(crc)^p[i]] ^ (crc >> 8)
	}
	return ^crc
}

func Update(crc uint64, tab *Table, p []byte) (out uint64) {
	return update(crc, tab, p)
}

func (d *digest) Write(p []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc64.(*digest).Write called on nil"))
	}
	d.crc = update(d.crc, d.tab, p)
	return int32(len(p)), nil
}

func (d *digest) Sum64() (s uint64) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc64.(*digest).Sum64 called on nil"))
	}
	return d.crc
}

func (d *digest) Sum(in []byte) (out []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc64.(*digest).Sum called on nil"))
	}
	s := d.Sum64()
	_ = s
	return []byte(moxierun.Push(in, byte(s>>56), byte(s>>48), byte(s>>40), byte(s>>32), byte(s>>24), byte(s>>16), byte(s>>8), byte(s)))
}

func Checksum(data []byte, tab *Table) (sum uint64) {
	return update(0, tab, data)
}

func tableSum(t *Table) (sum uint64) {
	b := make([]byte, 0, 2048)
	_ = b
	if t != nil {
		for _, x := range t.words {
			_ = x
			b = byteorder.BEAppendUint64(b, x)
		}
	}
	return Checksum(b, MakeTable(ISO))
}

//mxtogo:generated stringer
func (v Table) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v digest) String() string {
	return string(moxierun.Render(v))
}
