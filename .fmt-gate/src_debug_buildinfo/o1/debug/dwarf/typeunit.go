package dwarf

import (
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/strconv"
)

type typeUnit struct {
	unit
	toff  Offset
	name  []byte
	cache Type
}

func (d *Data) parseTypes(name []byte, types []byte) (_r0 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).parseTypes called on nil"))
	}
	b := makeBuf(d, &unknownFormat{}, name, 0, types)
	_ = b

	var base Offset
	_ = base
	var n Offset
	_ = n
	var dwarf64 bool
	_ = dwarf64
	var hdroff Offset
	_ = hdroff
	var vers int32
	_ = vers
	var ao uint64
	_ = ao
	var atable map[uint32]abbrev
	_ = atable
	var err error
	_ = err
	var asize uint8
	_ = asize
	var sig uint64
	_ = sig
	var toff uint32
	_ = toff
	var to64 uint64
	_ = to64
	var boff Offset
	_ = boff
	for int32(len(b.data)) > 0 {
		base = b.off
		n, dwarf64 = b.unitLength()
		if n != Offset(uint32(n)) {
			b.error(moxierun.Lit("type unit length overflow"))
			return b.err
		}
		hdroff = b.off
		vers = int32(b.uint16())
		if vers != 4 {
			b.error(moxierun.Concat(moxierun.Lit("unsupported DWARF version "), []byte(strconv.Itoa(vers))))
			return b.err
		}
		if !dwarf64 {
			ao = uint64(b.uint32())
		} else {
			ao = b.uint64()
		}
		atable, err = d.parseAbbrev(ao, vers)
		if err != nil {
			return err
		}
		asize = b.uint8()
		sig = b.uint64()
		if !dwarf64 {
			toff = b.uint32()
		} else {
			to64 = b.uint64()
			if to64 != uint64(uint32(to64)) {
				b.error(moxierun.Lit("type unit type offset overflow"))
				return b.err
			}
			toff = uint32(to64)
		}
		boff = b.off
		d.typeSigs[sig] = &typeUnit{unit: unit{base: base, off: boff, data: b.bytes(int32(n - (b.off - hdroff))), atable: atable, asize: int32(asize), vers: vers, is64: dwarf64}, toff: Offset(toff), name: name}
		if b.err != nil {
			return b.err
		}
	}
	return nil
}

func (d *Data) sigToType(sig uint64) (_r0 Type, _r1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).sigToType called on nil"))
	}
	tu := d.typeSigs[sig]
	_ = tu
	if tu == nil {
		return nil, fmt.Errorf(moxierun.Lit("no type unit with signature %v"), sig)
	}
	if tu.cache != nil {
		return moxierun.Clone(tu.cache), nil
	}
	b := makeBuf(d, tu, tu.name, tu.off, tu.data)
	_ = b
	r := &typeUnitReader{d: d, tu: tu, b: b}
	_ = r
	t, err := d.readType(tu.name, r, tu.toff, map[Offset]Type{}, nil)
	_ = t
	_ = err
	if err != nil {
		return nil, err
	}
	tu.cache = t
	return moxierun.Clone(t), nil
}

type typeUnitReader struct {
	d   *Data
	tu  *typeUnit
	b   buf
	err error
}

func (tur *typeUnitReader) Seek(off Offset) {
	if tur == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*typeUnitReader).Seek called on nil"))
	}
	tur.err = nil
	doff := off - tur.tu.off
	_ = doff
	if doff < 0 || doff >= Offset(int32(len(tur.tu.data))) {
		tur.err = fmt.Errorf(moxierun.Lit("%s: offset %d out of range; max %d"), tur.tu.name, doff, int32(len(tur.tu.data)))
		return
	}
	tur.b = makeBuf(tur.d, tur.tu, tur.tu.name, off, moxierun.Reslice(tur.tu.data, int32(doff), int32(len(tur.tu.data))))
}

func (tur *typeUnitReader) AddressSize() (_r0 int32) {
	if tur == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*typeUnitReader).AddressSize called on nil"))
	}
	return tur.tu.unit.asize
}

func (tur *typeUnitReader) Next() (_r0 *Entry, _r1 error) {
	if tur == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*typeUnitReader).Next called on nil"))
	}
	if tur.err != nil {
		return nil, tur.err
	}
	if int32(len(tur.tu.data)) == 0 {
		return nil, nil
	}
	e := tur.b.entry(nil, &tur.tu.unit)
	_ = e
	if tur.b.err != nil {
		tur.err = tur.b.err
		return nil, tur.err
	}
	return e, nil
}

func (tur *typeUnitReader) clone() (_r0 typeReader) {
	if tur == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*typeUnitReader).clone called on nil"))
	}
	return &typeUnitReader{d: tur.d, tu: tur.tu, b: makeBuf(tur.d, tur.tu, tur.tu.name, tur.tu.off, tur.tu.data)}
}

func (tur *typeUnitReader) offset() (_r0 Offset) {
	if tur == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*typeUnitReader).offset called on nil"))
	}
	return tur.b.off
}

//mxtogo:generated stringer
func (v typeUnit) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v typeUnitReader) String() string {
	return string(moxierun.Render(v))
}
