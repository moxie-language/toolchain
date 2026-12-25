package dwarf

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

type Type interface {
	Common() *CommonType
	String() string
	Size() int64
}

type CommonType struct {
	ByteSize int64
	Name     []byte
}

func (c *CommonType) Common() (_r0 *CommonType) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*CommonType).Common called on nil"))
	}
	return c
}

func (c *CommonType) Size() (_r0 int64) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*CommonType).Size called on nil"))
	}
	return c.ByteSize
}

type BasicType struct {
	CommonType
	BitSize       int64
	BitOffset     int64
	DataBitOffset int64
}

func (b *BasicType) Basic() (_r0 *BasicType) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*BasicType).Basic called on nil"))
	}
	return b
}

func (t BasicType) String() (_r0 string) {
	if int32(len(t.Name)) != 0 {
		return string(t.Name)
	}
	return string(moxierun.Lit("?"))
}

type CharType struct {
	BasicType
}

type UcharType struct {
	BasicType
}

type IntType struct {
	BasicType
}

type UintType struct {
	BasicType
}

type FloatType struct {
	BasicType
}

type ComplexType struct {
	BasicType
}

type BoolType struct {
	BasicType
}

type AddrType struct {
	BasicType
}

type UnspecifiedType struct {
	BasicType
}

type QualType struct {
	CommonType
	Qual []byte
	Type Type
}

func (t QualType) String() (_r0 string) {
	return string(moxierun.ConcatN([][]byte{[]byte(t.Qual), moxierun.Lit(" "), []byte(t.Type.String())}))
}

func (t *QualType) Size() (_r0 int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*QualType).Size called on nil"))
	}
	return t.Type.Size()
}

type ArrayType struct {
	CommonType
	Type          Type
	StrideBitSize int64
	Count         int64
}

func (t ArrayType) String() (_r0 string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(strconv.FormatInt(t.Count, 10)), moxierun.Lit("]"), []byte(t.Type.String())}))
}

func (t *ArrayType) Size() (_r0 int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*ArrayType).Size called on nil"))
	}
	if t.Count == -1 {
		return 0
	}
	return t.Count * t.Type.Size()
}

type VoidType struct {
	CommonType
}

func (t VoidType) String() (_r0 string) { return string(moxierun.Lit("void")) }

type PtrType struct {
	CommonType
	Type Type
}

func (t PtrType) String() (_r0 string) {
	return string(moxierun.Concat(moxierun.Lit("*"), []byte(t.Type.String())))
}

type StructType struct {
	CommonType
	StructName []byte
	Kind       []byte
	Field      []*StructField
	Incomplete bool
}

type StructField struct {
	Name          []byte
	Type          Type
	ByteOffset    int64
	ByteSize      int64
	BitOffset     int64
	DataBitOffset int64
	BitSize       int64
}

func (t StructType) String() (_r0 string) {
	if int32(len(t.StructName)) != 0 {
		return string(moxierun.ConcatN([][]byte{[]byte(t.Kind), moxierun.Lit(" "), []byte(t.StructName)}))
	}
	return string(t.Defn())
}

func (f *StructField) bitOffset() (_r0 int64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*StructField).bitOffset called on nil"))
	}
	if f.BitOffset != 0 {
		return f.BitOffset
	}
	return f.DataBitOffset
}

func (t *StructType) Defn() (_r0 []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*StructType).Defn called on nil"))
	}
	s := []byte(t.Kind)
	_ = s
	if int32(len(t.StructName)) != 0 {
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(" "), []byte(t.StructName)})
	}
	if t.Incomplete {
		s = moxierun.Concat([]byte(s), moxierun.Lit(" /*incomplete*/"))
		return []byte(s)
	}
	s = moxierun.Concat([]byte(s), moxierun.Lit(" {"))
	for __moxie_i, f := range t.Field {
		_ = __moxie_i
		_ = f
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit("; "))
		}
		s = moxierun.ConcatN([][]byte{[]byte(s), []byte(f.Name), moxierun.Lit(" "), []byte(f.Type.String())})
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit("@"), []byte(strconv.FormatInt(f.ByteOffset, 10))})
		if f.BitSize > 0 {
			s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(" : "), []byte(strconv.FormatInt(f.BitSize, 10))})
			s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit("@"), []byte(strconv.FormatInt(f.bitOffset(), 10))})
		}
	}
	s = moxierun.Concat([]byte(s), moxierun.Lit("}"))
	return []byte(s)
}

type EnumType struct {
	CommonType
	EnumName []byte
	Val      []*EnumValue
}

type EnumValue struct {
	Name []byte
	Val  int64
}

func (t EnumType) String() (_r0 string) {
	s := moxierun.Lit("enum")
	_ = s
	if int32(len(t.EnumName)) != 0 {
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(" "), []byte(t.EnumName)})
	}
	s = moxierun.Concat([]byte(s), moxierun.Lit(" {"))
	for __moxie_i, v := range t.Val {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit("; "))
		}
		s = moxierun.ConcatN([][]byte{[]byte(s), []byte(v.Name), moxierun.Lit("="), []byte(strconv.FormatInt(v.Val, 10))})
	}
	s = moxierun.Concat([]byte(s), moxierun.Lit("}"))
	return string(s)
}

type FuncType struct {
	CommonType
	ReturnType Type
	ParamType  []Type
}

func (t FuncType) String() (_r0 string) {
	s := moxierun.Lit("func(")
	_ = s
	for __moxie_i, pt := range t.ParamType {
		_ = __moxie_i
		_ = pt
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(", "))
		}
		s = moxierun.Concat([]byte(s), []byte(pt.String()))
	}
	s = moxierun.Concat([]byte(s), moxierun.Lit(")"))
	if t.ReturnType != nil {
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(" "), []byte(t.ReturnType.String())})
	}
	return string(s)
}

type DotDotDotType struct {
	CommonType
}

func (t DotDotDotType) String() (_r0 string) { return string(moxierun.Lit("...")) }

type TypedefType struct {
	CommonType
	Type Type
}

func (t TypedefType) String() (_r0 string) { return string(t.Name) }

func (t *TypedefType) Size() (_r0 int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*TypedefType).Size called on nil"))
	}
	return t.Type.Size()
}

type UnsupportedType struct {
	CommonType
	Tag Tag
}

func (t UnsupportedType) String() (_r0 string) {
	if int32(len(t.Name)) != 0 {
		return string(t.Name)
	}
	return string(moxierun.ConcatN([][]byte{[]byte(t.Name), moxierun.Lit("(unsupported type "), []byte(t.Tag.String()), moxierun.Lit(")")}))
}

type typeReader interface {
	Seek(Offset)
	Next() (*Entry, error)
	clone() typeReader
	offset() Offset
	AddressSize() int32
}

func (d *Data) Type(off Offset) (_r0 Type, _r1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).Type called on nil"))
	}
	return d.readType(moxierun.Lit("info"), d.Reader(), off, d.typeCache, nil)
}

type typeFixer struct {
	typedefs   []*TypedefType
	arraytypes []*Type
}

func (tf *typeFixer) recordArrayType(t *Type) {
	if tf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*typeFixer).recordArrayType called on nil"))
	}
	if t == nil {
		return
	}
	_, ok := (*t).(*ArrayType)
	_ = ok
	if ok {
		tf.arraytypes = moxierun.Push(tf.arraytypes, t)
	}
}

func (tf *typeFixer) apply() {
	if tf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*typeFixer).apply called on nil"))
	}
	for _, t := range tf.typedefs {
		_ = t
		t.Common().ByteSize = t.Type.Size()
	}
	for _, t := range tf.arraytypes {
		_ = t
		zeroArray(t)
	}
}

type childReader struct {
	e         *Entry
	r         typeReader
	name      []byte
	nextDepth int32
	err       error
}

func (s *childReader) next() (out *Entry) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*childReader).next called on nil"))
	}
	if !s.e.Children {
		return nil
	}
	var kid *Entry
	_ = kid
	var err1 error
	_ = err1
	for {
		kid, err1 = s.r.Next()
		if err1 != nil {
			s.err = err1
			return nil
		}
		if kid == nil {
			s.err = &DecodeError{[]byte(s.name), s.r.offset(), moxierun.Lit("unexpected end of DWARF entries")}
			return nil
		}
		if kid.Tag == 0 {
			if s.nextDepth > 0 {
				s.nextDepth--
				continue
			}
			return nil
		}
		if kid.Children {
			s.nextDepth++
		}
		if s.nextDepth > 0 {
			continue
		}
		return kid
	}
	panic("moxie: unreachable")
}

func (d *Data) typeOfEntry(ent *Entry, name []byte, r typeReader, typeCache map[Offset]Type, fixups *typeFixer) (out Type, oerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).typeOfEntry called on nil"))
	}
	tval := ent.Val(AttrType)
	_ = tval
	switch toff := tval.(type) {
	case *valOffset:
		return d.readType([]byte(name), r.clone(), Offset(*toff), typeCache, fixups)
	case *valUint64:
		return d.sigToType(uint64(*toff))
	default:

		return &VoidType{}, nil
	}
	panic("moxie: unreachable")
}

func (d *Data) readType(name []byte, r typeReader, off Offset, typeCache map[Offset]Type, fixups *typeFixer) (_r0 Type, _r1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).readType called on nil"))
	}
	if t, ok := typeCache[off]; ok {
		return moxierun.Clone(t), nil
	}
	r.Seek(off)
	e, err := r.Next()
	_ = e
	_ = err
	if err != nil {
		return nil, err
	}
	addressSize := r.AddressSize()
	_ = addressSize
	if e == nil || e.Offset != off {
		return nil, &DecodeError{[]byte(name), off, moxierun.Lit("no type at offset")}
	}

	if fixups == nil {
		var fixer typeFixer
		_ = fixer
		defer fixer.apply()
		fixups = &fixer
	}

	var typ Type
	_ = typ

	st := &childReader{e: e, r: r, name: []byte(name)}
	_ = st
	switch e.Tag {
	case TagArrayType:

		t := &ArrayType{}
		typ = t
		typeCache[off] = t
		if t.Type, err = d.typeOfEntry(e, []byte(name), r, typeCache, fixups); err != nil {
			goto Error
		}
		if okv, okok := e.Val(AttrStrideSize).(*valInt64); okok {
			t.StrideBitSize = int64(*okv)
		}

		var dims []int64
		var kid *Entry
		for kid = st.next(); ; kid = st.next() {
			if st.err != nil {
				err = st.err
				goto Error
			}
			if kid == nil {
				break
			}

			switch kid.Tag {
			case TagSubrangeType:
				count, ok := valInt(kid.Val(AttrCount))
				if !ok {

					count, ok = valInt(kid.Val(AttrUpperBound))
					if ok {
						count++
					} else if int32(len(dims)) == 0 {
						count = -1
					}
				}
				dims = moxierun.Push(dims, count)
			case TagEnumerationType:
				err = &DecodeError{[]byte(name), kid.Offset, moxierun.Lit("cannot handle enumeration type as array bound")}
				goto Error
			}
		}
		if int32(len(dims)) == 0 {

			dims = []int64{-1}
		}
		t.Count = dims[0]
		for i := int32(int32(len(dims)) - 1); i >= 1; i-- {
			t.Type = &ArrayType{Type: t.Type, Count: dims[i]}
		}
	case TagBaseType:

		var tname []byte
		if okv, okok := valString(e.Val(AttrName)); okok {
			tname = okv
		}
		enc, ok := valInt(e.Val(AttrEncoding))
		if !ok {
			err = &DecodeError{[]byte(tname), e.Offset, moxierun.Concat(moxierun.Lit("missing encoding attribute for "), []byte(tname))}
			goto Error
		}
		switch enc {
		default:
			err = &DecodeError{[]byte(tname), e.Offset, moxierun.Lit("unrecognized encoding attribute value")}
			goto Error
		case encAddress:
			typ = &AddrType{}
		case encBoolean:
			typ = &BoolType{}
		case encComplexFloat:
			typ = &ComplexType{}
			if moxierun.BytesEqual([]byte(tname), moxierun.Lit("complex")) {

				var byteSize int64
				_ = byteSize
				if v, okb := valInt(e.Val(AttrByteSize)); okb {
					byteSize = v
				}
				switch byteSize {
				case 8:
					tname = moxierun.Lit("complex float")
				case 16:
					tname = moxierun.Lit("complex double")
				}
			}
		case encFloat:
			typ = &FloatType{}
		case encSigned:
			typ = &IntType{}
		case encUnsigned:
			typ = &UintType{}
		case encSignedChar:
			typ = &CharType{}
		case encUnsignedChar:
			typ = &UcharType{}
		}
		typeCache[off] = typ
		t := typ.(interface {
			Basic() *BasicType
		}).
			Basic()
		t.Name = []byte(tname)
		if okv, okok := valInt(e.Val(AttrBitSize)); okok {
			t.BitSize = okv
		}
		haveBitOffset := false
		haveDataBitOffset := false
		t.BitOffset, haveBitOffset = valInt(e.Val(AttrBitOffset))
		t.DataBitOffset, haveDataBitOffset = valInt(e.Val(AttrDataBitOffset))
		if haveBitOffset && haveDataBitOffset {
			err = &DecodeError{[]byte(tname), e.Offset, moxierun.Lit("duplicate bit offset attributes")}
			goto Error
		}
	case TagClassType, TagStructType, TagUnionType:

		t := &StructType{}
		typ = t
		typeCache[off] = t
		switch e.Tag {
		case TagClassType:
			t.Kind = moxierun.Lit("class")
		case TagStructType:
			t.Kind = moxierun.Lit("struct")
		case TagUnionType:
			t.Kind = moxierun.Lit("union")
		}
		if okv, okok := valString(e.Val(AttrName)); okok {
			t.StructName = okv
		}
		t.Incomplete = e.Val(AttrDeclaration) != nil
		t.Field = make([]*StructField, 0, 8)
		var lastFieldType *Type
		var lastFieldBitSize int64
		var lastFieldByteOffset int64
		var kid *Entry
		for kid = st.next(); ; kid = st.next() {
			if st.err != nil {
				err = st.err
				goto Error
			}
			if kid == nil {
				break
			}
			if kid.Tag != TagMember {
				continue
			}
			f := &StructField{}
			_ = f
			if f.Type, err = d.typeOfEntry(kid, []byte(name), r, typeCache, fixups); err != nil {
				goto Error
			}
			switch loc := kid.Val(AttrDataMemberLoc).(type) {
			case *valBytes:

				b := makeBuf(d, &unknownFormat{}, moxierun.Lit("location"), 0, loc.b)
				if b.uint8() != uint8(opPlusUconst) {
					err = &DecodeError{[]byte(name), kid.Offset, moxierun.Lit("unexpected opcode")}
					goto Error
				}
				f.ByteOffset = int64(b.uint32())
				if b.err != nil {
					err = b.err
					goto Error
				}
			case *valInt64:
				f.ByteOffset = int64(*loc)
			}
			if okv, okok := valString(kid.Val(AttrName)); okok {
				f.Name = okv
			}
			if okv, okok := valInt(kid.Val(AttrByteSize)); okok {
				f.ByteSize = okv
			}
			haveBitOffset := false
			_ = haveBitOffset
			haveDataBitOffset := false
			_ = haveDataBitOffset
			f.BitOffset, haveBitOffset = valInt(kid.Val(AttrBitOffset))
			f.DataBitOffset, haveDataBitOffset = valInt(kid.Val(AttrDataBitOffset))
			if haveBitOffset && haveDataBitOffset {
				err = &DecodeError{[]byte(name), e.Offset, moxierun.Lit("duplicate bit offset attributes")}
				goto Error
			}
			if okv, okok := valInt(kid.Val(AttrBitSize)); okok {
				f.BitSize = okv
			}
			t.Field = moxierun.Push(t.Field, f)
			if lastFieldBitSize == 0 && lastFieldByteOffset == f.ByteOffset && !moxierun.BytesEqual([]byte(t.Kind), moxierun.Lit("union")) {

				fixups.recordArrayType(lastFieldType)
			}
			lastFieldType = &f.Type
			lastFieldByteOffset = f.ByteOffset
			lastFieldBitSize = f.BitSize
		}
		if !moxierun.BytesEqual([]byte(t.Kind), moxierun.Lit("union")) {
			b, ok := valInt(e.Val(AttrByteSize))
			_ = b
			_ = ok
			if ok && b == lastFieldByteOffset {

				fixups.recordArrayType(lastFieldType)
			}
		}
	case TagConstType, TagVolatileType, TagRestrictType:

		t := &QualType{}
		typ = t
		typeCache[off] = t
		if t.Type, err = d.typeOfEntry(e, []byte(name), r, typeCache, fixups); err != nil {
			goto Error
		}
		switch e.Tag {
		case TagConstType:
			t.Qual = moxierun.Lit("const")
		case TagRestrictType:
			t.Qual = moxierun.Lit("restrict")
		case TagVolatileType:
			t.Qual = moxierun.Lit("volatile")
		}
	case TagEnumerationType:

		t := &EnumType{}
		typ = t
		typeCache[off] = t
		if okv, okok := valString(e.Val(AttrName)); okok {
			t.EnumName = okv
		}
		t.Val = make([]*EnumValue, 0, 8)
		var kid *Entry
		for kid = st.next(); ; kid = st.next() {
			if st.err != nil {
				err = st.err
				goto Error
			}
			if kid == nil {
				break
			}
			if kid.Tag == TagEnumerator {
				f := &EnumValue{}
				_ = f
				if okv, okok := valString(kid.Val(AttrName)); okok {
					f.Name = okv
				}
				if okv, okok := valInt(kid.Val(AttrConstValue)); okok {
					f.Val = okv
				}
				var n int32 = int32(len(t.Val))
				_ = n
				if n >= int32(cap(t.Val)) {
					val := make([]*EnumValue, n, n*2)
					_ = val
					copy(val, t.Val)
					t.Val = val
				}
				t.Val = moxierun.Reslice(t.Val, int32(0), int32(n+1))
				t.Val[n] = f
			}
		}
	case TagPointerType:

		t := &PtrType{}
		typ = t
		typeCache[off] = t
		if e.Val(AttrType) == nil {
			t.Type = &VoidType{}
			break
		}
		t.Type, err = d.typeOfEntry(e, []byte(name), r, typeCache, fixups)
	case TagSubroutineType:

		t := &FuncType{}
		typ = t
		typeCache[off] = t
		if t.ReturnType, err = d.typeOfEntry(e, []byte(name), r, typeCache, fixups); err != nil {
			goto Error
		}
		t.ParamType = make([]Type, 0, 8)
		var kid *Entry
		for kid = st.next(); ; kid = st.next() {
			if st.err != nil {
				err = st.err
				goto Error
			}
			if kid == nil {
				break
			}
			var tkid Type
			_ = tkid
			switch kid.Tag {
			default:
				continue
			case TagFormalParameter:
				if tkid, err = d.typeOfEntry(kid, []byte(name), r, typeCache, fixups); err != nil {
					goto Error
				}
			case TagUnspecifiedParameters:
				tkid = &DotDotDotType{}
			}
			t.ParamType = moxierun.Push(t.ParamType, tkid)
		}
	case TagTypedef:

		t := &TypedefType{}
		typ = t
		typeCache[off] = t
		if okv, okok := valString(e.Val(AttrName)); okok {
			t.Name = okv
		}
		t.Type, err = d.typeOfEntry(e, []byte(name), r, typeCache, fixups)
	case TagUnspecifiedType:

		t := &UnspecifiedType{}
		typ = t
		typeCache[off] = t
		if okv, okok := valString(e.Val(AttrName)); okok {
			t.Name = okv
		}
	default:

		t := &UnsupportedType{}
		typ = t
		typeCache[off] = t
		t.Tag = e.Tag
		if okv, okok := valString(e.Val(AttrName)); okok {
			t.Name = okv
		}
	}
	if err != nil {
		goto Error
	}
	{
		b, ok := valInt(e.Val(AttrByteSize))
		_ = b
		_ = ok
		if !ok {
			b = -1
			switch t := typ.(type) {
			case *TypedefType:

				fixups.typedefs = moxierun.Push(fixups.typedefs, t)
			case *PtrType:
				b = int64(addressSize)
			}
		}
		typ.Common().ByteSize = b
	}
	return moxierun.Clone(typ), nil
Error:
	delete(typeCache, off)

	return nil, err
}

func zeroArray(t *Type) {
	at := (*t).(*ArrayType)
	_ = at
	if at.Type.Size() == 0 {
		return
	}

	tt := *at
	_ = tt
	tt.Count = 0
	*t = &tt
}

//mxtogo:generated stringer
func (v CommonType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CharType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v UcharType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v IntType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v UintType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v FloatType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ComplexType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v BoolType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AddrType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v UnspecifiedType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v StructField) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v EnumValue) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v typeFixer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v childReader) String() string {
	return string(moxierun.Render(v))
}
