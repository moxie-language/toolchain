package crc32

import (
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/internal/byteorder"
	"moxieout/moxierun"
)

var Size int32 = 4

var IEEE uint32 = 0xedb88320

var Castagnoli uint32 = 0x82f63b78

var Koopman uint32 = 0xeb31d82e

type Table struct {
	words []uint32
}

type CRC32 struct {
	archState
	ieeeTable        *Table
	ieeeTable8       [][]uint32
	ieeeArch         bool
	ieeeInited       bool
	castagnoliTable  *Table
	castagnoliTable8 [][]uint32
	castagnoliArch   bool
	castagnoliInited bool
}

func NewCRC32() (c *CRC32) {
	c = &CRC32{}
	c.ieeeTable = simpleMakeTable(IEEE)
	c.initIEEE()
	return c
}

func (c *CRC32) initIEEE() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).initIEEE called on nil"))
	}
	if c.ieeeInited {
		return
	}
	if archAvailableIEEE() {
		c.archInitIEEE()
		c.ieeeArch = true
	} else {
		c.ieeeTable8 = slicingMakeTable(IEEE)
	}
	c.ieeeInited = true
}

func (c *CRC32) initCastagnoli() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).initCastagnoli called on nil"))
	}
	if c.castagnoliInited {
		return
	}
	c.castagnoliTable = simpleMakeTable(Castagnoli)
	if archAvailableCastagnoli() {
		c.archInitCastagnoli()
		c.castagnoliArch = true
	} else {
		c.castagnoliTable8 = slicingMakeTable(Castagnoli)
	}
	c.castagnoliInited = true
}

func (c *CRC32) IEEETable() (tab *Table) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).IEEETable called on nil"))
	}
	return c.ieeeTable
}

func (c *CRC32) MakeTable(poly uint32) (tab *Table) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).MakeTable called on nil"))
	}
	switch poly {
	case IEEE:
		c.initIEEE()
		return c.ieeeTable
	case Castagnoli:
		c.initCastagnoli()
		return c.castagnoliTable
	default:
		return simpleMakeTable(poly)
	}
	panic("moxie: unreachable")
}

type digest struct {
	crc uint32
	tab *Table
	c   *CRC32
}

func (c *CRC32) New(tab *Table) (h hash.Hash32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).New called on nil"))
	}
	if tab == c.ieeeTable {
		c.initIEEE()
	}
	return &digest{0, tab, c}
}

func (c *CRC32) NewIEEE() (h hash.Hash32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).NewIEEE called on nil"))
	}
	return c.New(c.ieeeTable)
}

func (d *digest) Size() (size int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*digest).Size called on nil"))
	}
	return Size
}

func (d *digest) BlockSize() (size int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*digest).BlockSize called on nil"))
	}
	return 1
}

func (d *digest) Reset() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*digest).Reset called on nil"))
	}
	d.crc = 0
}

var magic = moxierun.Lit("crc\x01")

var marshaledSize int32 = int32(len(magic)) + 4 + 4

func (d *digest) AppendBinary(b []byte) (out []byte, aerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*digest).AppendBinary called on nil"))
	}
	out = b
	out = moxierun.Push(out, magic...)
	out = byteorder.BEAppendUint32(out, d.c.tableSum(d.tab))
	out = byteorder.BEAppendUint32(out, d.crc)
	return []byte(out), nil
}

func (d *digest) MarshalBinary() (out []byte, merr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*digest).MarshalBinary called on nil"))
	}
	return d.AppendBinary(make([]byte, 0, marshaledSize))
}

func (d *digest) UnmarshalBinary(b []byte) (uerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*digest).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < int32(len(magic)) || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic)))), magic) {
		return errors.New(moxierun.Lit("hash/crc32: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize {
		return errors.New(moxierun.Lit("hash/crc32: invalid hash state size"))
	}
	if d.c.tableSum(d.tab) != byteorder.BEUint32At(b, 4) {
		return errors.New(moxierun.Lit("hash/crc32: tables do not match"))
	}
	d.crc = byteorder.BEUint32At(b, 8)
	return nil
}

func (d *digest) Clone() (cl hash.Cloner, cerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*digest).Clone called on nil"))
	}
	r := *d
	_ = r
	return &r, nil
}

func (c *CRC32) update(crc uint32, tab *Table, p []byte, checkInitIEEE bool) (out uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).update called on nil"))
	}
	switch {
	case c.castagnoliInited && tab == c.castagnoliTable:
		if c.castagnoliArch {
			return c.archUpdateCastagnoli(crc, p)
		}
		return slicingUpdate(crc, c.castagnoliTable8, p)
	case tab == c.ieeeTable:
		if checkInitIEEE {
			c.initIEEE()
		}
		if c.ieeeArch {
			return c.archUpdateIEEE(crc, p)
		}
		return slicingUpdate(crc, c.ieeeTable8, p)
	default:
		return simpleUpdate(crc, tab.words, p)
	}
	panic("moxie: unreachable")
}

func (c *CRC32) Update(crc uint32, tab *Table, p []byte) (out uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).Update called on nil"))
	}
	return c.update(crc, tab, p, true)
}

func (d *digest) Write(p []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*digest).Write called on nil"))
	}
	d.crc = d.c.update(d.crc, d.tab, p, false)
	return int32(len(p)), nil
}

func (d *digest) Sum32() (s uint32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*digest).Sum32 called on nil"))
	}
	return d.crc
}

func (d *digest) Sum(in []byte) (out []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*digest).Sum called on nil"))
	}
	s := d.Sum32()
	_ = s
	return []byte(moxierun.Push(in, byte(s>>24), byte(s>>16), byte(s>>8), byte(s)))
}

func (c *CRC32) Checksum(data []byte, tab *Table) (sum uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).Checksum called on nil"))
	}
	return c.Update(0, tab, data)
}

func (c *CRC32) ChecksumIEEE(data []byte) (sum uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).ChecksumIEEE called on nil"))
	}
	c.initIEEE()
	if c.ieeeArch {
		return c.archUpdateIEEE(0, data)
	}
	return slicingUpdate(0, c.ieeeTable8, data)
}

func (c *CRC32) tableSum(t *Table) (sum uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).tableSum called on nil"))
	}
	b := make([]byte, 0, 1024)
	_ = b
	if t != nil {
		for _, x := range t.words {
			_ = x
			b = byteorder.BEAppendUint32(b, x)
		}
	}
	return c.ChecksumIEEE(b)
}

//mxtogo:generated stringer
func (v Table) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CRC32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v digest) String() string {
	return string(moxierun.Render(v))
}
