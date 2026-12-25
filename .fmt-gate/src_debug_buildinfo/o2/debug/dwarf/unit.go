package dwarf

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

type unit struct {
	base   Offset
	off    Offset
	data   []byte
	atable map[uint32]abbrev
	*unit5
	asize int32
	vers  int32
	is64  bool
	utype uint8
}

type unit5 struct {
	addrBase       uint64
	strOffsetsBase uint64
	rngListsBase   uint64
	locListsBase   uint64
}

func (u *unit) version() (_r0 int32) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*unit).version called on nil"))
	}
	return u.vers
}

func (u *unit) dwarf64() (_r0 bool, _r1 bool) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*unit).dwarf64 called on nil"))
	}
	return u.is64, true
}

func (u *unit) addrsize() (_r0 int32) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*unit).addrsize called on nil"))
	}
	return u.asize
}

func (u *unit) addrBase() (_r0 uint64) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*unit).addrBase called on nil"))
	}
	if u.unit5 != nil {
		return u.unit5.addrBase
	}
	return 0
}

func (u *unit) strOffsetsBase() (_r0 uint64) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*unit).strOffsetsBase called on nil"))
	}
	if u.unit5 != nil {
		return u.unit5.strOffsetsBase
	}
	return 0
}

func (u *unit) rngListsBase() (_r0 uint64) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*unit).rngListsBase called on nil"))
	}
	if u.unit5 != nil {
		return u.unit5.rngListsBase
	}
	return 0
}

func (u *unit) locListsBase() (_r0 uint64) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*unit).locListsBase called on nil"))
	}
	if u.unit5 != nil {
		return u.unit5.locListsBase
	}
	return 0
}

func (d *Data) parseUnits() (_r0 []unit, _r1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).parseUnits called on nil"))
	}
	var nunit int32 = 0
	_ = nunit
	b := makeBuf(d, &unknownFormat{}, moxierun.Lit("info"), 0, d.info)
	_ = b
	for int32(len(b.data)) > 0 {
		length, _ := b.unitLength()
		_ = length
		if length != Offset(uint32(length)) {
			b.error(moxierun.Lit("unit length overflow"))
			break
		}
		b.skip(int32(length))
		if length > 0 {
			nunit++
		}
	}
	if b.err != nil {
		return nil, b.err
	}

	b = makeBuf(d, &unknownFormat{}, moxierun.Lit("info"), 0, d.info)
	units := make([]unit, nunit)
	_ = units
	for __moxie_i := range units {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		u := &units[i]
		_ = u
		u.base = b.off
		var n Offset
		_ = n
		if b.err != nil {
			return nil, b.err
		}
		for n == 0 {
			n, u.is64 = b.unitLength()
		}
		dataOff := b.off
		_ = dataOff
		vers := b.uint16()
		_ = vers
		if vers < 2 || vers > 5 {
			b.error(moxierun.Concat(moxierun.Lit("unsupported DWARF version "), []byte(strconv.Itoa(int32(vers)))))
			break
		}
		u.vers = int32(vers)
		if vers >= 5 {
			u.utype = b.uint8()
			u.asize = int32(b.uint8())
		}
		var abbrevOff uint64
		_ = abbrevOff
		if u.is64 {
			abbrevOff = b.uint64()
		} else {
			abbrevOff = uint64(b.uint32())
		}
		atable, err := d.parseAbbrev(abbrevOff, u.vers)
		_ = atable
		_ = err
		if err != nil {
			if b.err == nil {
				b.err = err
			}
			break
		}
		u.atable = atable
		if vers < 5 {
			u.asize = int32(b.uint8())
		}
		switch u.utype {
		case utSkeleton, utSplitCompile:
			b.uint64()
		case utType, utSplitType:
			b.uint64()
			if u.is64 {

				b.uint64()
			} else {
				b.uint32()
			}
		}
		u.off = b.off
		u.data = b.bytes(int32(n - (b.off - dataOff)))
	}
	if b.err != nil {
		return nil, b.err
	}
	return moxierun.Clone(units), nil
}

func (d *Data) offsetToUnit(off Offset) (_r0 int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).offsetToUnit called on nil"))
	}
	var (
		lo       = int32(0)
		hi int32 = int32(int32(len(d.unit)))
	)
	_ = lo
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if d.unit[mid].off > off {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	next := lo
	_ = next
	if next == 0 {
		return -1
	}
	u := &d.unit[next-1]
	_ = u
	if u.off <= off && off < u.off+Offset(int32(len(u.data))) {
		return next - 1
	}
	return -1
}

func (d *Data) collectDwarf5BaseOffsets(u *unit) (_r0 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).collectDwarf5BaseOffsets called on nil"))
	}
	if u.unit5 == nil {
		moxierun.Fatal(moxierun.Lit("expected unit5 to be set up already"))
	}
	b := makeBuf(d, u, moxierun.Lit("info"), u.off, u.data)
	_ = b
	cu := b.entry(nil, u)
	_ = cu
	if cu == nil {

		return b.err
	}
	if iAddrBase, ok := valInt(cu.Val(AttrAddrBase)); ok {
		u.unit5.addrBase = uint64(iAddrBase)
	}
	if iStrOffsetsBase, ok := valInt(cu.Val(AttrStrOffsetsBase)); ok {
		u.unit5.strOffsetsBase = uint64(iStrOffsetsBase)
	}
	if iRngListsBase, ok := valInt(cu.Val(AttrRnglistsBase)); ok {
		u.unit5.rngListsBase = uint64(iRngListsBase)
	}
	if iLocListsBase, ok := valInt(cu.Val(AttrLoclistsBase)); ok {
		u.unit5.locListsBase = uint64(iLocListsBase)
	}
	return nil
}

//mxtogo:generated stringer
func (v unit) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v unit5) String() string {
	return string(moxierun.Render(v))
}
