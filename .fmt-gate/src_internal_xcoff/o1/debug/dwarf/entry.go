package dwarf

import (
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/strconv"
)

type abbrev struct {
	tag      Tag
	children bool
	field    []afield
}

type afield struct {
	attr  Attr
	fmt   format
	class Class
	val   int64
}

func (d *Data) parseAbbrev(off uint64, vers int32) (_r0 map[uint32]abbrev, _r1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).parseAbbrev called on nil"))
	}
	if cached, ok := d.abbrevCache[off]; ok {
		return moxierun.Clone(cached), nil
	}
	data := d.abbrev
	_ = data
	if off > uint64(int32(len(data))) {
		data = nil
	} else {
		data = moxierun.Reslice(data, int32(off), int32(len(data)))
	}
	b := makeBuf(d, &unknownFormat{}, moxierun.Lit("abbrev"), 0, data)
	_ = b

	m := map[uint32]abbrev{}
	_ = m
	var id uint32
	_ = id
	var n int32
	_ = n
	var b1 buf
	_ = b1
	var tag, fm uint64
	_ = tag
	_ = fm
	var a abbrev
	_ = a
	var i int32
	_ = i
	for {

		id = uint32(b.uint32())
		if id == 0 {
			break
		}

		n = 0
		b1 = b
		b1.uintVar()
		b1.uint8()
		for {
			tag = b1.uintVar()
			fm = b1.uintVar()
			if tag == 0 && fm == 0 {
				break
			}
			if format(fm) == formImplicitConst {
				b1.int32()
			}
			n++
		}
		if b1.err != nil {
			return nil, b1.err
		}

		a = abbrev{}
		a.tag = Tag(b.uintVar())
		a.children = b.uint8() != 0
		a.field = make([]afield, n)
		for i = 0; i < int32(int32(len(a.field))); i++ {
			a.field[i].attr = Attr(b.uintVar())
			a.field[i].fmt = format(b.uintVar())
			a.field[i].class = formToClass(a.field[i].fmt, a.field[i].attr, vers, &b)
			if a.field[i].fmt == formImplicitConst {
				a.field[i].val = b.int32()
			}
		}
		b.uintVar()
		b.uintVar()
		m[id] = a
	}
	if b.err != nil {
		return nil, b.err
	}
	d.abbrevCache[off] = m
	return moxierun.Clone(m), nil
}

func _attrIsExprloc() (_r0 map[Attr]bool) {
	return map[Attr]bool{0x02: true, 0x0B: true, 0x0C: true, 0x0D: true, 0x19: true, 0x22: true, 0x2A: true, 0x2E: true, 0x2F: true, 0x37: true, 0x38: true, 0x40: true, 0x46: true, 0x48: true, 0x4A: true, 0x4D: true, 0x4E: true, 0x4F: true, 0x50: true, 0x51: true}
}

func _attrPtrClass() (_r0 map[Attr]Class) {
	return map[Attr]Class{0x02: ClassLocListPtr, 0x10: ClassLinePtr, 0x19: ClassLocListPtr, 0x2A: ClassLocListPtr, 0x2C: ClassRangeListPtr, 0x38: ClassLocListPtr, 0x40: ClassLocListPtr, 0x43: ClassMacPtr, 0x46: ClassLocListPtr, 0x48: ClassLocListPtr, 0x4A: ClassLocListPtr, 0x4D: ClassLocListPtr, 0x55: ClassRangeListPtr, 0x72: ClassStrOffsetsPtr, 0x73: ClassAddrPtr, 0x74: ClassRngListsPtr, 0x8C: ClassLocListPtr}

}

func formToClass(form format, attr Attr, vers int32, b *buf) (_r0 Class) {
	aie := _attrIsExprloc()
	_ = aie
	apc := _attrPtrClass()
	_ = apc
	switch form {
	default:
		b.error(moxierun.Lit("cannot determine class of unknown attribute form"))
		return 0
	case formIndirect:
		return ClassUnknown
	case formAddr, formAddrx, formAddrx1, formAddrx2, formAddrx3, formAddrx4:
		return ClassAddress
	case formDwarfBlock1, formDwarfBlock2, formDwarfBlock4, formDwarfBlock:

		if aie[attr] {
			return ClassExprLoc
		}
		return ClassBlock
	case formData1, formData2, formData4, formData8, formSdata, formUdata, formData16, formImplicitConst:

		if class, ok := apc[attr]; vers < 4 && ok {
			return class
		}
		return ClassConstant
	case formFlag, formFlagPresent:
		return ClassFlag
	case formRefAddr, formRef1, formRef2, formRef4, formRef8, formRefUdata, formRefSup4, formRefSup8:
		return ClassReference
	case formRefSig8:
		return ClassReferenceSig
	case formString, formStrp, formStrx, formStrpSup, formLineStrp, formStrx1, formStrx2, formStrx3, formStrx4:
		return ClassString
	case formSecOffset:

		if class, ok := apc[attr]; ok {
			return class
		}
		return ClassUnknown
	case formExprloc:
		return ClassExprLoc
	case formGnuRefAlt:
		return ClassReferenceAlt
	case formGnuStrpAlt:
		return ClassStringAlt
	case formLoclistx:
		return ClassLocList
	case formRnglistx:
		return ClassRngList
	}
	panic("moxie: unreachable")
}

type Entry struct {
	Offset   Offset
	Tag      Tag
	Children bool
	Field    []Field
}

type fieldValue interface {
	isFieldValue()
}

type valUint64 uint64

func (*valUint64) isFieldValue() {
}

type valBytes struct {
	b []byte
}

func (*valBytes) isFieldValue() {
}

type valInt64 int64

func (*valInt64) isFieldValue() {
}

type valBool bool

func (*valBool) isFieldValue() {
}

type valOffset Offset

func (*valOffset) isFieldValue() {
}

type valStr struct {
	b []byte
}

func (*valStr) isFieldValue() {
}

func valInt(v fieldValue) (out int64, ok bool) {
	if t, isInt := v.(*valInt64); isInt {
		return int64(*t), true
	}
	return 0, false
}

func valUint(v fieldValue) (out uint64, ok bool) {
	if t, isUint := v.(*valUint64); isUint {
		return uint64(*t), true
	}
	return 0, false
}

func valOff(v fieldValue) (out Offset, ok bool) {
	if t, isOff := v.(*valOffset); isOff {
		return Offset(*t), true
	}
	return 0, false
}

func valString(v fieldValue) (out []byte, ok bool) {
	if t, isStr := v.(*valStr); isStr {
		return []byte(t.b), true
	}
	return nil, false
}

type Field struct {
	Attr  Attr
	Val   fieldValue
	Class Class
}

type Class int32

const (
	ClassUnknown Class = 0

	ClassAddress = Class(1)

	ClassBlock = Class(2)

	ClassConstant = Class(3)

	ClassExprLoc = Class(4)

	ClassFlag = Class(5)

	ClassLinePtr = Class(6)

	ClassLocListPtr = Class(7)

	ClassMacPtr = Class(8)

	ClassRangeListPtr = Class(9)

	ClassReference = Class(10)

	ClassReferenceSig = Class(11)

	ClassString = Class(12)

	ClassReferenceAlt = Class(13)

	ClassStringAlt = Class(14)

	ClassAddrPtr = Class(15)

	ClassLocList = Class(16)

	ClassRngList = Class(17)

	ClassRngListsPtr = Class(18)

	ClassStrOffsetsPtr = Class(19)
)

//go:generate stringer -type=Class
func (i Class) GoString() (_r0 []byte) {
	return []byte(moxierun.Concat(moxierun.Lit("dwarf."), []byte(i.String())))
}

func (e *Entry) Val(a Attr) (_r0 fieldValue) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Entry).Val called on nil"))
	}
	if f := e.AttrField(a); f != nil {
		return f.Val
	}
	return nil
}

func (e *Entry) AttrField(a Attr) (_r0 *Field) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Entry).AttrField called on nil"))
	}
	for __moxie_i, f := range e.Field {
		_ = __moxie_i
		_ = f
		var i int32 = int32(__moxie_i)
		_ = i
		if f.Attr == a {
			return &e.Field[i]
		}
	}
	return nil
}

type Offset uint32

func (b *buf) resolveStrx(strBase uint64, stroff uint64) (sval []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).resolveStrx called on nil"))
	}
	stroff += strBase
	if uint64(int32(stroff)) != stroff {
		b.error(moxierun.Lit("DW_FORM_strx offset out of range"))
	}
	b1 := makeBuf(b.dwarf, b.format, moxierun.Lit("str_offsets"), 0, b.dwarf.strOffsets)
	_ = b1
	b1.skip(int32(stroff))
	c64, _ := b.format.dwarf64()
	_ = c64
	if c64 {
		stroff = b1.uint64()
	} else {
		stroff = uint64(b1.uint32())
	}
	if b1.err != nil {
		b.err = b1.err
		return moxierun.Lit("")
	}
	if uint64(int32(stroff)) != stroff {
		b.error(moxierun.Lit("DW_FORM_strx indirect offset out of range"))
	}
	b1 = makeBuf(b.dwarf, b.format, moxierun.Lit("str"), 0, b.dwarf.str)
	b1.skip(int32(stroff))
	sval = b1.string()
	if b1.err != nil {
		b.err = b1.err
	}
	return []byte(sval)
}

func (b *buf) resolveRnglistx(rnglistsBase uint64, rngoff uint64) (out uint64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).resolveRnglistx called on nil"))
	}
	d64, _ := b.format.dwarf64()
	_ = d64
	if d64 {
		rngoff *= 8
	} else {
		rngoff *= 4
	}
	rngoff += rnglistsBase
	if uint64(int32(rngoff)) != rngoff {
		b.error(moxierun.Lit("DW_FORM_rnglistx offset out of range"))
	}
	b1 := makeBuf(b.dwarf, b.format, moxierun.Lit("rnglists"), 0, b.dwarf.rngLists)
	_ = b1
	b1.skip(int32(rngoff))
	if d64 {
		rngoff = b1.uint64()
	} else {
		rngoff = uint64(b1.uint32())
	}
	if b1.err != nil {
		b.err = b1.err
		return 0
	}
	if uint64(int32(rngoff)) != rngoff {
		b.error(moxierun.Lit("DW_FORM_rnglistx indirect offset out of range"))
	}
	return rnglistsBase + rngoff
}

func (b *buf) entry(cu *Entry, u *unit) (_r0 *Entry) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).entry called on nil"))
	}
	atab, ubase, vers := u.atable, u.base, u.vers
	_ = atab
	_ = ubase
	_ = vers
	off := b.off
	_ = off
	id := uint32(b.uint32())
	_ = id
	if id == 0 {
		return &Entry{}
	}
	a, ok := atab[id]
	_ = a
	_ = ok
	if !ok {
		b.error(moxierun.Lit("unknown abbreviation table index"))
		return nil
	}
	e := &Entry{Offset: off, Tag: a.tag, Children: a.children, Field: make([]Field, int32(len(a.field)))}
	_ = e

	var fm format
	_ = fm
	var val fieldValue
	_ = val
	var aoff uint64
	_ = aoff
	var addr uint64
	_ = addr
	var addrBase int64
	_ = addrBase
	var err error
	_ = err
	var fvers int32
	_ = fvers
	var is64 bool
	_ = is64
	var known bool
	_ = known
	var soff uint64
	_ = soff
	var sbuf buf
	_ = sbuf
	var uStrBase int64
	_ = uStrBase
	var loff uint64
	_ = loff
	var uRngBase int64
	_ = uRngBase
	for __moxie_i := range e.Field {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		e.Field[i].Attr = a.field[i].attr
		e.Field[i].Class = a.field[i].class
		fm = a.field[i].fmt
		if fm == formIndirect {
			fm = format(b.uintVar())
			e.Field[i].Class = formToClass(fm, a.field[i].attr, vers, b)
		}
		switch fm {
		default:
			b.error(moxierun.Concat(moxierun.Lit("unknown entry attr format 0x"), []byte(strconv.FormatInt(int64(fm), 16))))

		case formAddr:
			val = func() fieldValue {
				__moxie_iface_tmp := valUint64(b.addr())
				return &__moxie_iface_tmp
			}()
		case formAddrx, formAddrx1, formAddrx2, formAddrx3, formAddrx4:
			switch fm {
			case formAddrx:
				aoff = uint64(b.uint32())
			case formAddrx1:
				aoff = uint64(b.uint8())
			case formAddrx2:
				aoff = uint64(b.uint16())
			case formAddrx3:
				aoff = uint64(b.uint24())
			case formAddrx4:
				aoff = uint64(b.uint32())
			}
			if moxierun.BytesEqual(b.dwarf.addr, nil) {
				b.error(moxierun.Lit("DW_FORM_addrx with no .debug_addr section"))
			}
			if b.err != nil {
				return nil
			}
			addrBase = int64(u.addrBase())
			addr, err = b.dwarf.debugAddr(b.format, uint64(addrBase), aoff)
			if err != nil {
				if b.err == nil {
					b.err = err
				}
				return nil
			}

			val = func() fieldValue {
				__moxie_iface_tmp := valUint64(addr)
				return &__moxie_iface_tmp
			}()

		case formDwarfBlock1:
			val = &valBytes{b.bytes(int32(b.uint8()))}
		case formDwarfBlock2:
			val = &valBytes{b.bytes(int32(b.uint16()))}
		case formDwarfBlock4:
			val = &valBytes{b.bytes(int32(b.uint32()))}
		case formDwarfBlock:
			val = &valBytes{b.bytes(int32(b.uint32()))}

		case formData1:
			val = func() fieldValue {
				__moxie_iface_tmp := valInt64(int64(b.uint8()))
				return &__moxie_iface_tmp
			}()
		case formData2:
			val = func() fieldValue {
				__moxie_iface_tmp := valInt64(int64(b.uint16()))
				return &__moxie_iface_tmp
			}()
		case formData4:
			val = func() fieldValue {
				__moxie_iface_tmp := valInt64(int64(b.uint32()))
				return &__moxie_iface_tmp
			}()
		case formData8:
			val = func() fieldValue {
				__moxie_iface_tmp := valInt64(int64(b.uint64()))
				return &__moxie_iface_tmp
			}()
		case formData16:
			val = &valBytes{b.bytes(16)}
		case formSdata:
			val = func() fieldValue {
				__moxie_iface_tmp := valInt64(int64(b.int32()))
				return &__moxie_iface_tmp
			}()
		case formUdata:
			val = func() fieldValue {
				__moxie_iface_tmp := valInt64(int64(b.uintVar()))
				return &__moxie_iface_tmp
			}()
		case formImplicitConst:
			val = func() fieldValue {
				__moxie_iface_tmp := valInt64(a.field[i].val)
				return &__moxie_iface_tmp
			}()

		case formFlag:
			val = func() fieldValue {
				__moxie_iface_tmp := valBool(b.uint8() == 1)
				return &__moxie_iface_tmp
			}()

		case formFlagPresent:

			val = func() fieldValue {
				__moxie_iface_tmp := valBool(true)
				return &__moxie_iface_tmp
			}()

		case formRefAddr:
			fvers = b.format.version()
			if fvers == 0 {
				b.error(moxierun.Lit("unknown version for DW_FORM_ref_addr"))
			} else if fvers == 2 {
				val = func() fieldValue {
					__moxie_iface_tmp := valOffset(Offset(b.addr()))
					return &__moxie_iface_tmp
				}()
			} else {
				is64, known = b.format.dwarf64()
				if !known {
					b.error(moxierun.Lit("unknown size for DW_FORM_ref_addr"))
				} else if is64 {
					val = func() fieldValue {
						__moxie_iface_tmp := valOffset(Offset(b.uint64()))
						return &__moxie_iface_tmp
					}()
				} else {
					val = func() fieldValue {
						__moxie_iface_tmp := valOffset(Offset(b.uint32()))
						return &__moxie_iface_tmp
					}()
				}
			}
		case formRef1:
			val = func() fieldValue {
				__moxie_iface_tmp := valOffset(Offset(b.uint8()) + ubase)
				return &__moxie_iface_tmp
			}()
		case formRef2:
			val = func() fieldValue {
				__moxie_iface_tmp := valOffset(Offset(b.uint16()) + ubase)
				return &__moxie_iface_tmp
			}()
		case formRef4:
			val = func() fieldValue {
				__moxie_iface_tmp := valOffset(Offset(b.uint32()) + ubase)
				return &__moxie_iface_tmp
			}()
		case formRef8:
			val = func() fieldValue {
				__moxie_iface_tmp := valOffset(Offset(b.uint64()) + ubase)
				return &__moxie_iface_tmp
			}()
		case formRefUdata:
			val = func() fieldValue {
				__moxie_iface_tmp := valOffset(Offset(b.uint32()) + ubase)
				return &__moxie_iface_tmp
			}()

		case formString:
			val = &valStr{b.string()}
		case formStrp, formLineStrp:

			is64, known = b.format.dwarf64()
			if !known {
				b.error(moxierun.Lit("unknown size for DW_FORM_strp/line_strp"))
			} else if is64 {
				soff = b.uint64()
			} else {
				soff = uint64(b.uint32())
			}
			if uint64(int32(soff)) != soff {
				b.error(moxierun.Lit("DW_FORM_strp/line_strp offset out of range"))
			}
			if b.err != nil {
				return nil
			}
			if fm == formStrp {
				sbuf = makeBuf(b.dwarf, b.format, moxierun.Lit("str"), 0, b.dwarf.str)
			} else {
				if int32(len(b.dwarf.lineStr)) == 0 {
					b.error(moxierun.Lit("DW_FORM_line_strp with no .debug_line_str section"))
					return nil
				}
				sbuf = makeBuf(b.dwarf, b.format, moxierun.Lit("line_str"), 0, b.dwarf.lineStr)
			}
			sbuf.skip(int32(soff))
			val = &valStr{sbuf.string()}
			if sbuf.err != nil {
				b.err = sbuf.err
				return nil
			}
		case formStrx, formStrx1, formStrx2, formStrx3, formStrx4:
			switch fm {
			case formStrx:
				soff = b.uintVar()
			case formStrx1:
				soff = uint64(b.uint8())
			case formStrx2:
				soff = uint64(b.uint16())
			case formStrx3:
				soff = uint64(b.uint24())
			case formStrx4:
				soff = uint64(b.uint32())
			}
			if int32(len(b.dwarf.strOffsets)) == 0 {
				b.error(moxierun.Lit("DW_FORM_strx with no .debug_str_offsets section"))
			}
			is64, known = b.format.dwarf64()
			if !known {
				b.error(moxierun.Lit("unknown offset size for DW_FORM_strx"))
			}
			if b.err != nil {
				return nil
			}
			if is64 {
				soff *= 8
			} else {
				soff *= 4
			}
			uStrBase = int64(u.strOffsetsBase())
			val = &valStr{b.resolveStrx(uint64(uStrBase), soff)}
		case formStrpSup:
			is64, known = b.format.dwarf64()
			if !known {
				b.error(moxierun.Lit("unknown size for DW_FORM_strp_sup"))
			} else if is64 {
				val = func() fieldValue {
					__moxie_iface_tmp := valInt64(int64(b.uint64()))
					return &__moxie_iface_tmp
				}()
			} else {
				val = func() fieldValue {
					__moxie_iface_tmp := valInt64(int64(b.uint32()))
					return &__moxie_iface_tmp
				}()
			}

		case formSecOffset, formGnuRefAlt, formGnuStrpAlt:
			is64, known = b.format.dwarf64()
			if !known {
				b.error(moxierun.Concat(moxierun.Lit("unknown size for form 0x"), []byte(strconv.FormatInt(int64(fm), 16))))
			} else if is64 {
				val = func() fieldValue {
					__moxie_iface_tmp := valInt64(int64(b.uint64()))
					return &__moxie_iface_tmp
				}()
			} else {
				val = func() fieldValue {
					__moxie_iface_tmp := valInt64(int64(b.uint32()))
					return &__moxie_iface_tmp
				}()
			}

		case formExprloc:
			val = &valBytes{b.bytes(int32(b.uint32()))}

		case formRefSig8:

			val = func() fieldValue {
				__moxie_iface_tmp := valUint64(b.uint64())
				return &__moxie_iface_tmp
			}()
		case formRefSup4:
			val = func() fieldValue {
				__moxie_iface_tmp := valUint64(b.uint32())
				return &__moxie_iface_tmp
			}()
		case formRefSup8:
			val = func() fieldValue {
				__moxie_iface_tmp := valUint64(b.uint64())
				return &__moxie_iface_tmp
			}()

		case formLoclistx:
			val = func() fieldValue {
				__moxie_iface_tmp := valInt64(int64(b.uintVar()))
				return &__moxie_iface_tmp
			}()

		case formRnglistx:
			loff = b.uintVar()
			uRngBase = int64(u.rngListsBase())
			val = func() fieldValue {
				__moxie_iface_tmp := valUint64(b.resolveRnglistx(uint64(uRngBase), uint64(loff)))
				return &__moxie_iface_tmp
			}()
		}
		e.Field[i].Val = val
	}
	if b.err != nil {
		return nil
	}
	return e
}

type Reader struct {
	b            buf
	d            *Data
	err          error
	unit         int32
	lastUnit     bool
	lastChildren bool
	lastSibling  Offset
	cu           *Entry
}

func (d *Data) Reader() (_r0 *Reader) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).Reader called on nil"))
	}
	r := &Reader{d: d}
	_ = r
	r.Seek(0)
	return r
}

func (r *Reader) AddressSize() (_r0 int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Reader).AddressSize called on nil"))
	}
	return r.d.unit[r.unit].asize
}

func (r *Reader) ByteOrder() (_r0 binary.ByteOrder) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Reader).ByteOrder called on nil"))
	}
	return r.b.order
}

func (r *Reader) Seek(off Offset) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Reader).Seek called on nil"))
	}
	d := r.d
	_ = d
	r.err = nil
	r.lastChildren = false
	if off == 0 {
		if int32(len(d.unit)) == 0 {
			return
		}
		u0 := &d.unit[0]
		_ = u0
		r.unit = 0
		r.b = makeBuf(r.d, u0, moxierun.Lit("info"), u0.off, u0.data)
		r.collectDwarf5BaseOffsets(u0)
		r.cu = nil
		return
	}
	i := d.offsetToUnit(off)
	_ = i
	if i == -1 {
		r.err = errors.New(moxierun.Lit("offset out of range"))
		return
	}
	if i != r.unit {
		r.cu = nil
	}
	u := &d.unit[i]
	_ = u
	r.unit = i
	r.b = makeBuf(r.d, u, moxierun.Lit("info"), off, moxierun.Reslice(u.data, int32(off-u.off), int32(len(u.data))))
	r.collectDwarf5BaseOffsets(u)
}

func (r *Reader) maybeNextUnit() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Reader).maybeNextUnit called on nil"))
	}
	for int32(len(r.b.data)) == 0 && r.unit+1 < int32(len(r.d.unit)) {
		r.nextUnit()
	}
}

func (r *Reader) nextUnit() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Reader).nextUnit called on nil"))
	}
	r.unit++
	u := &r.d.unit[r.unit]
	_ = u
	r.b = makeBuf(r.d, u, moxierun.Lit("info"), u.off, u.data)
	r.cu = nil
	r.collectDwarf5BaseOffsets(u)
}

func (r *Reader) collectDwarf5BaseOffsets(u *unit) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Reader).collectDwarf5BaseOffsets called on nil"))
	}
	if u.vers < 5 || u.unit5 != nil {
		return
	}
	u.unit5 = &unit5{}
	if err := r.d.collectDwarf5BaseOffsets(u); err != nil {
		r.err = err
	}
}

func (r *Reader) Next() (_r0 *Entry, _r1 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Reader).Next called on nil"))
	}
	if r.err != nil {
		return nil, r.err
	}
	r.maybeNextUnit()
	if int32(len(r.b.data)) == 0 {
		return nil, nil
	}
	u := &r.d.unit[r.unit]
	_ = u
	e := r.b.entry(r.cu, u)
	_ = e
	if r.b.err != nil {
		r.err = r.b.err
		return nil, r.err
	}
	r.lastUnit = false
	if e != nil {
		r.lastChildren = e.Children
		if r.lastChildren {
			if off, ok := e.Val(AttrSibling).(*valOffset); ok {
				r.lastSibling = Offset(*off)
			}
		}
		if e.Tag == TagCompileUnit || e.Tag == TagPartialUnit {
			r.lastUnit = true
			r.cu = e
		}
	} else {
		r.lastChildren = false
	}
	return e, nil
}

func (r *Reader) SkipChildren() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Reader).SkipChildren called on nil"))
	}
	if r.err != nil || !r.lastChildren {
		return
	}

	if r.lastSibling >= r.b.off {
		r.Seek(r.lastSibling)
		return
	}
	if r.lastUnit && r.unit+1 < int32(len(r.d.unit)) {
		r.nextUnit()
		return
	}
	for {
		e, err := r.Next()
		_ = e
		_ = err
		if err != nil || e == nil || e.Tag == 0 {
			break
		}
		if e.Children {
			r.SkipChildren()
		}
	}
}

func (r *Reader) clone() (_r0 typeReader) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Reader).clone called on nil"))
	}
	return r.d.Reader()
}

func (r *Reader) offset() (_r0 Offset) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Reader).offset called on nil"))
	}
	return r.b.off
}

func (r *Reader) SeekPC(pc uint64) (_r0 *Entry, _r1 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Reader).SeekPC called on nil"))
	}
	uidx := r.unit
	_ = uidx

	var u *unit
	_ = u
	var e *Entry
	_ = e
	var err error
	_ = err
	var ranges [][]uint64
	_ = ranges
	for i := int32(0); i < int32(len(r.d.unit)); i++ {
		if uidx >= int32(len(r.d.unit)) {
			uidx = 0
		}
		r.err = nil
		r.lastChildren = false
		r.unit = uidx
		r.cu = nil
		u = &r.d.unit[uidx]
		r.b = makeBuf(r.d, u, moxierun.Lit("info"), u.off, u.data)
		r.collectDwarf5BaseOffsets(u)
		e, err = r.Next()
		if err != nil {
			return nil, err
		}
		if e == nil || e.Tag == 0 {
			return nil, ErrUnknownPC
		}
		ranges, err = r.d.Ranges(e)
		if err != nil {
			return nil, err
		}
		for _, pcs := range ranges {
			_ = pcs
			if pcs[0] <= pc && pc < pcs[1] {
				return e, nil
			}
		}
		uidx++
	}
	return nil, ErrUnknownPC
}

func (d *Data) Ranges(e *Entry) (_r0 [][]uint64, _r1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).Ranges called on nil"))
	}
	var ret [][]uint64
	_ = ret
	low, lowOK := e.Val(AttrLowpc).(*valUint64)
	_ = low
	_ = lowOK
	var lowv uint64
	_ = lowv
	if lowOK {
		lowv = uint64(*low)
	}
	var high uint64
	_ = high
	var highOK bool
	_ = highOK
	highField := e.AttrField(AttrHighpc)
	_ = highField
	if highField != nil {
		switch highField.Class {
		case ClassAddress:
			hv, hvOK := highField.Val.(*valUint64)
			if hvOK {
				high = uint64(*hv)
				highOK = true
			}
		case ClassConstant:
			off, ok := highField.Val.(*valInt64)
			if ok {
				high = lowv + uint64(*off)
				highOK = true
			}
		}
	}
	if lowOK && highOK {
		ret = moxierun.Push(ret, []uint64{lowv, high})
	}
	var u *unit
	_ = u
	if uidx := d.offsetToUnit(e.Offset); uidx >= 0 && uidx < int32(len(d.unit)) {
		u = &d.unit[uidx]
	}
	if u != nil && u.vers >= 5 && !moxierun.BytesEqual(d.rngLists, nil) {

		field := e.AttrField(AttrRanges)
		_ = field
		if field == nil {
			return moxierun.Clone(ret), nil
		}
		switch field.Class {
		case ClassRangeListPtr:
			rngOff, rngOK := valInt(field.Val)
			if !rngOK {
				return moxierun.Clone(ret), nil
			}
			cu, base, err := d.baseAddressForEntry(e)
			if err != nil {
				return nil, err
			}
			return d.dwarf5Ranges(u, cu, base, rngOff, ret)
		case ClassRngList:
			rnglist, ok := valUint(field.Val)
			if !ok {
				return moxierun.Clone(ret), nil
			}
			cu, base, err := d.baseAddressForEntry(e)
			if err != nil {
				return nil, err
			}
			return d.dwarf5Ranges(u, cu, base, int64(rnglist), ret)
		default:
			return moxierun.Clone(ret), nil
		}
	}

	ranges, rangesOK := e.Val(AttrRanges).(*valInt64)
	_ = ranges
	_ = rangesOK
	if rangesOK && !moxierun.BytesEqual(d.ranges, nil) {
		_, base, err := d.baseAddressForEntry(e)
		_ = base
		_ = err
		if err != nil {
			return nil, err
		}
		return d.dwarf2Ranges(u, base, int64(*ranges), ret)
	}
	return moxierun.Clone(ret), nil
}

func (d *Data) baseAddressForEntry(e *Entry) (_r0 *Entry, _r1 uint64, _r2 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).baseAddressForEntry called on nil"))
	}
	var cu *Entry
	_ = cu
	if e.Tag == TagCompileUnit {
		cu = e
	} else {
		i := d.offsetToUnit(e.Offset)
		_ = i
		if i == -1 {
			return nil, 0, errors.New(moxierun.Lit("no unit for entry"))
		}
		u := &d.unit[i]
		_ = u
		b := makeBuf(d, u, moxierun.Lit("info"), u.off, u.data)
		_ = b
		cu = b.entry(nil, u)
		if b.err != nil {
			return nil, 0, b.err
		}
	}
	if cuEntry, cuEntryOK := cu.Val(AttrEntrypc).(*valUint64); cuEntryOK {
		return cu, uint64(*cuEntry), nil
	} else if cuLow, cuLowOK := cu.Val(AttrLowpc).(*valUint64); cuLowOK {
		return cu, uint64(*cuLow), nil
	}
	return cu, 0, nil
}

func (d *Data) dwarf2Ranges(u *unit, base uint64, ranges int64, ret [][]uint64) (_r0 [][]uint64, _r1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).dwarf2Ranges called on nil"))
	}
	if ranges < 0 || ranges > int64(int32(len(d.ranges))) {
		return nil, fmt.Errorf(moxierun.Lit("invalid range offset %d (max %d)"), ranges, int32(len(d.ranges)))
	}
	rb := makeBuf(d, u, moxierun.Lit("ranges"), Offset(ranges), moxierun.Reslice(d.ranges, int32(ranges), int32(len(d.ranges))))
	_ = rb
	for int32(len(rb.data)) > 0 {
		low := rb.addr()
		_ = low
		high := rb.addr()
		_ = high
		if low == 0 && high == 0 {
			break
		}
		if low == ^uint64(0)>>uint32((8-u.addrsize())*8) {
			base = high
		} else {
			ret = moxierun.Push(ret, []uint64{base + low, base + high})
		}
	}
	return moxierun.Clone(ret), nil
}

func (d *Data) dwarf5Ranges(u *unit, cu *Entry, base uint64, ranges int64, ret [][]uint64) (_r0 [][]uint64, _r1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).dwarf5Ranges called on nil"))
	}
	if ranges < 0 || ranges > int64(int32(len(d.rngLists))) {
		return nil, fmt.Errorf(moxierun.Lit("invalid rnglist offset %d (max %d)"), ranges, int32(len(d.ranges)))
	}
	var addrBase int64
	_ = addrBase
	if cu != nil {
		if okv, okok := cu.Val(AttrAddrBase).(*valInt64); okok {
			addrBase = int64(*okv)
		}
	}
	rb := makeBuf(d, u, moxierun.Lit("rnglists"), 0, d.rngLists)
	_ = rb
	rb.skip(int32(ranges))
	for {
		opcode := rb.uint8()
		_ = opcode
		switch opcode {
		case rleEndOfList:
			if rb.err != nil {
				return nil, rb.err
			}
			return moxierun.Clone(ret), nil
		case rleBaseAddressx:
			baseIdx := rb.uintVar()
			var err error
			base, err = d.debugAddr(u, uint64(addrBase), uint64(baseIdx))
			if err != nil {
				return nil, err
			}
		case rleStartxEndx:
			startIdx := rb.uintVar()
			endIdx := rb.uintVar()
			start, err := d.debugAddr(u, uint64(addrBase), uint64(startIdx))
			if err != nil {
				return nil, err
			}
			end, err := d.debugAddr(u, uint64(addrBase), uint64(endIdx))
			if err != nil {
				return nil, err
			}
			ret = moxierun.Push(ret, []uint64{start, end})
		case rleStartxLength:
			startIdx := rb.uintVar()
			ln := rb.uintVar()
			start, err := d.debugAddr(u, uint64(addrBase), uint64(startIdx))
			if err != nil {
				return nil, err
			}
			ret = moxierun.Push(ret, []uint64{start, start + uint64(ln)})
		case rleOffsetPair:
			off1 := rb.uintVar()
			off2 := rb.uintVar()
			ret = moxierun.Push(ret, []uint64{base + uint64(off1), base + uint64(off2)})
		case rleBaseAddress:
			base = rb.addr()
		case rleStartEnd:
			start := rb.addr()
			end := rb.addr()
			ret = moxierun.Push(ret, []uint64{start, end})
		case rleStartLength:
			start := rb.addr()
			ln := rb.uintVar()
			ret = moxierun.Push(ret, []uint64{start, start + uint64(ln)})
		}
	}
	panic("moxie: unreachable")
}

func (d *Data) debugAddr(df dataFormat, addrBase uint64, idx uint64) (_r0 uint64, _r1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).debugAddr called on nil"))
	}
	off := idx*uint64(df.addrsize()) + addrBase
	_ = off
	if uint64(int32(off)) != off {
		return 0, errors.New(moxierun.Lit("offset out of range"))
	}
	b := makeBuf(d, df, moxierun.Lit("addr"), 0, d.addr)
	_ = b
	b.skip(int32(off))
	val := b.addr()
	_ = val
	if b.err != nil {
		return 0, b.err
	}
	return val, nil
}

func (v abbrev) String() string {
	return string(moxierun.Render(v))
}

func (v afield) String() string {
	return string(moxierun.Render(v))
}

func (v Entry) String() string {
	return string(moxierun.Render(v))
}

func (v valBytes) String() string {
	return string(moxierun.Render(v))
}

func (v valStr) String() string {
	return string(moxierun.Render(v))
}

func (v Field) String() string {
	return string(moxierun.Render(v))
}

func (v Reader) String() string {
	return string(moxierun.Render(v))
}
