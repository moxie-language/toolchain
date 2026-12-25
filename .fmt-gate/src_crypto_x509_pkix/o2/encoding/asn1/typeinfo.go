package asn1

import (
	"moxieout/array"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

type aKind uint8

const (
	akInvalid       aKind = 0
	akBool                = aKind(1)
	akInt                 = aKind(2)
	akInt8                = aKind(3)
	akInt16               = aKind(4)
	akInt32               = aKind(5)
	akInt64               = aKind(6)
	akUint                = aKind(7)
	akUint8               = aKind(8)
	akUint16              = aKind(9)
	akUint32              = aKind(10)
	akUint64              = aKind(11)
	akUintptr             = aKind(12)
	akFloat32             = aKind(13)
	akFloat64             = aKind(14)
	akComplex64           = aKind(15)
	akComplex128          = aKind(16)
	akBytes               = aKind(17)
	akUnsafePointer       = aKind(18)
	akChan                = aKind(19)
	akInterface           = aKind(20)
	akPointer             = aKind(21)
	akSlice               = aKind(22)
	akArray               = aKind(23)
	akFunc                = aKind(24)
	akMap                 = aKind(25)
	akStruct              = aKind(26)
)

var _kindMask byte = 31

var _flagNamed byte = 32

const (
	_sfAnonymous = 1 << 0
	_sfHasTag    = 1 << 1
	_sfExported  = 1 << 2
)

type _rawType struct {
	meta uint8
}

type _elemType struct {
	_rawType
	numMethod uint16
	ptrTo     *_rawType
	elem      *_rawType
}

type _ptrType struct {
	_rawType
	numMethod uint16
	elem      *_rawType
}

type _structType struct {
	_rawType
	numMethod uint16
	ptrTo     *_rawType
	pkgpath   *byte
	size      uint32
	numField  uint16
	fields    _structFieldDesc
}

type _structFieldDesc struct {
	fieldType *_rawType
	data      unsafe.Pointer
}

type _sliceHeader struct {
	data unsafe.Pointer
	len  int32
	cap  int32
}

func (t *_rawType) kind() (r0 aKind) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).kind called on nil"))
	}
	if t == nil {
		return akInvalid
	}
	if uintptr(unsafe.Pointer(t))&0b11 != 0 {
		return akPointer
	}
	return aKind(t.meta & _kindMask)
}

func (t *_rawType) isNamed() (r0 bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).isNamed called on nil"))
	}
	if uintptr(unsafe.Pointer(t))&0b11 != 0 {
		return false
	}
	return t.meta&_flagNamed != 0
}

func (t *_rawType) underlying() (r0 *_rawType) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).underlying called on nil"))
	}
	if t.isNamed() {
		return (*_elemType)(unsafe.Pointer(t)).elem
	}
	return t
}

func (t *_rawType) size() (r0 uintptr) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).size called on nil"))
	}
	switch t.kind() {
	case akBool, akInt8, akUint8:
		return 1
	case akInt16, akUint16:
		return 2
	case akInt32, akUint32, akFloat32:
		return 4
	case akInt64, akUint64, akFloat64:
		return 8
	case akInt, akUint:
		return unsafe.Sizeof(int32(0))
	case akUintptr:
		return unsafe.Sizeof(uintptr(0))
	case akBytes:
		return unsafe.Sizeof(moxierun.Lit(""))
	case akUnsafePointer, akChan, akMap, akPointer:
		return unsafe.Sizeof(uintptr(0))
	case akSlice:
		return unsafe.Sizeof([]int32{})
	case akInterface:
		return 2 * unsafe.Sizeof(uintptr(0))
	case akStruct:
		return uintptr((*_structType)(unsafe.Pointer(t.underlying())).size)
	default:
		return 0
	}
	panic("moxie: unreachable")
}

func (t *_rawType) elem() (r0 *_rawType) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).elem called on nil"))
	}
	if tag := uintptr(unsafe.Pointer(t)) & 0b11; tag != 0 {

		return _rawTypeOf(unsafe.Pointer(uintptr(unsafe.Pointer(t)) - 1))
	}
	u := t.underlying()
	_ = u
	if u.kind() == akPointer {
		return (*_ptrType)(unsafe.Pointer(u)).elem
	}
	return (*_elemType)(unsafe.Pointer(u)).elem
}

func (t *_rawType) numField() (r0 int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).numField called on nil"))
	}
	return int32((*_structType)(unsafe.Pointer(t.underlying())).numField)
}

func (t *_rawType) fieldDesc(i int32) (r0 *_structFieldDesc) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).fieldDesc called on nil"))
	}
	st := (*_structType)(unsafe.Pointer(t.underlying()))
	_ = st
	fields := array.At(unsafe.Pointer(&st.fields), unsafe.Sizeof(_structFieldDesc{}), int32(st.numField))
	_ = fields
	return (*_structFieldDesc)(fields.Ptr(i))
}

func (t *_rawType) fieldType(i int32) (r0 *_rawType) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).fieldType called on nil"))
	}
	return t.fieldDesc(i).fieldType
}

func (t *_rawType) fieldData(i int32) (flags uint8, offset uintptr, name []byte, tag []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).fieldData called on nil"))
	}
	fd := t.fieldDesc(i)
	_ = fd
	p := (*byte)(fd.data)
	_ = p

	flags = *p
	p = (*byte)(unsafe.Add(unsafe.Pointer(p), 1))

	var shift uint32
	_ = shift
	for {
		b := *p
		_ = b
		offset |= uintptr(b&0x7f) << shift
		if b&0x80 == 0 {
			p = (*byte)(unsafe.Add(unsafe.Pointer(p), 1))
			break
		}
		shift += 7
		p = (*byte)(unsafe.Add(unsafe.Pointer(p), 1))
	}

	nameStart := unsafe.Pointer(p)
	_ = nameStart
	var nameLen int32 = 0
	_ = nameLen
	for *p != 0 {
		nameLen++
		p = (*byte)(unsafe.Add(unsafe.Pointer(p), 1))
	}
	name = unsafe.Slice((*byte)(nameStart), nameLen)
	p = (*byte)(unsafe.Add(unsafe.Pointer(p), 1))

	if flags&_sfHasTag != 0 {
		tagLen := int32(*p)
		_ = tagLen
		p = (*byte)(unsafe.Add(unsafe.Pointer(p), 1))
		tag = unsafe.Slice((*byte)(unsafe.Pointer(p)), tagLen)
	}
	return flags, offset, name, tag
}

func (t *_rawType) fieldOffset(i int32) (r0 uintptr) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).fieldOffset called on nil"))
	}
	_, off, _, _ := t.fieldData(i)
	_ = off
	return off
}

func (t *_rawType) fieldTag(i int32) (r0 []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).fieldTag called on nil"))
	}
	_, _, _, tag := t.fieldData(i)
	_ = tag
	return []byte(tag)
}

func (t *_rawType) fieldExported(i int32) (r0 bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).fieldExported called on nil"))
	}
	flags, _, _, _ := t.fieldData(i)
	_ = flags
	return flags&_sfExported != 0
}

func (t *_rawType) fieldName(i int32) (r0 []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).fieldName called on nil"))
	}
	_, _, name, _ := t.fieldData(i)
	_ = name
	return []byte(name)
}

func (t *_rawType) typeName() (r0 []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*_rawType).typeName called on nil"))
	}
	if !t.isNamed() {
		return nil
	}

	type _namedType struct {
		_rawType
		numMethod uint16
		ptrTo     *_rawType
		elem      *_rawType
		pkg       *byte
		name      byte
	}

	nt := (*_namedType)(unsafe.Pointer(t))
	_ = nt
	nameArr := array.At(unsafe.Pointer(&nt.name), unsafe.Sizeof(byte(0)), 0)
	_ = nameArr
	var n int32 = 0
	_ = n
	for *(*byte)(nameArr.Ptr(n)) != 0 {
		n++
	}
	return []byte(unsafe.Slice((*byte)(nameArr.Ptr(0)), n))
}

func zeroBytes(p unsafe.Pointer, n uintptr) {
	for i := uintptr(0); i < n; i++ {
		*(*byte)(unsafe.Add(p, i)) = 0
	}
}

func makeZero(a *runtime.Arena, t *_rawType) (r0 unsafe.Pointer) {
	sz := uintptr(t.size())
	_ = sz
	p := runtime.ArenaAlloc(a, sz)
	_ = p
	zeroBytes(p, sz)
	return p
}

func arenaBytes(a *runtime.Arena, src []byte) (dst []byte) {
	var n int32 = int32(len(src))
	_ = n
	if n == 0 {
		return nil
	}
	p := runtime.ArenaAlloc(a, uintptr(n))
	_ = p
	dst = unsafe.Slice((*byte)(p), n)
	memcpy(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), uintptr(n))
	return []byte(dst)
}

func arenaInts(a *runtime.Arena, src []int32) (dst []int32) {
	var n int32 = int32(len(src))
	_ = n
	if n <= 0 {
		return nil
	}
	p := runtime.ArenaAlloc(a, uintptr(n)*4)
	_ = p
	dst = unsafe.Slice((*int32)(p), n)
	for i := int32(0); i < n; i++ {
		dst[i] = src[i]
	}
	return dst
}

func makeSliceOf(a *runtime.Arena, elemType *_rawType, length int32, capacity int32) (r0 unsafe.Pointer) {
	elemSize := uintptr(elemType.size())
	_ = elemSize
	n := elemSize * uintptr(capacity)
	_ = n
	var dataPtr unsafe.Pointer
	_ = dataPtr
	if n > 0 {
		dataPtr = runtime.ArenaAlloc(a, n)
		zeroBytes(dataPtr, n)
	}
	hdr := (*_sliceHeader)(runtime.ArenaAlloc(a, uintptr(unsafe.Sizeof(_sliceHeader{}))))
	_ = hdr
	hdr.data = dataPtr
	hdr.len = length
	hdr.cap = capacity
	return unsafe.Pointer(hdr)
}

func sliceIndex(slicePtr unsafe.Pointer, elemType *_rawType, i int32) (r0 unsafe.Pointer) {
	hdr := (*_sliceHeader)(slicePtr)
	_ = hdr
	return unsafe.Add(hdr.data, elemType.size()*uintptr(i))
}

func memcpy(dst unsafe.Pointer, src unsafe.Pointer, n uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname memcpy is not implemented"))
}

//mxtogo:generated stringer
func (v _rawType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v _elemType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v _ptrType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v _structType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v _structFieldDesc) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v _sliceHeader) String() string {
	return string(moxierun.Render(v))
}
