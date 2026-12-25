package asn1

// Go-target replacement for typeinfo.mx. Moxie's asn1 reads the compiler's
// type-descriptor memory; a Go build has no such memory, so the same surface is
// provided over reflect and the raw-memory helpers keep Moxie's arena contract.

import (
	"moxieout/moxierun"
	"moxieout/runtime"

	"reflect"
	"unsafe"
)

type aKind uint8

const (
	akInvalid aKind = iota
	akBool
	akInt
	akInt8
	akInt16
	akInt32
	akInt64
	akUint
	akUint8
	akUint16
	akUint32
	akUint64
	akUintptr
	akFloat32
	akFloat64
	akComplex64
	akComplex128
	akBytes
	akUnsafePointer
	akChan
	akInterface
	akPointer
	akSlice
	akArray
	akFunc
	akMap
	akStruct
)

const _kindMask byte = 31
const _flagNamed byte = 32

const _sfAnonymous byte = 1
const _sfHasTag byte = 2
const _sfExported byte = 4

type _rawType struct {
	rt reflect.Type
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

var rawTypeCache = map[reflect.Type]*_rawType{}

// _rawTypeOf takes the boxed descriptor the emitter produces from
// unsafe.TypeOf, so descriptor identity survives interning.
func _rawTypeOf(p unsafe.Pointer) *_rawType {
	return _rawTypeReflect(moxierun.TypeFromDesc(p))
}

func _rawTypeReflect(t reflect.Type) *_rawType {
	if t == nil {
		return nil
	}
	if d, ok := rawTypeCache[t]; ok {
		return d
	}
	d := &_rawType{rt: t}
	rawTypeCache[t] = d
	return d
}

func (t *_rawType) kind() aKind {
	if t == nil || t.rt == nil {
		return akInvalid
	}
	switch t.rt.Kind() {
	case reflect.Bool:
		return akBool
	case reflect.Int:
		return akInt
	case reflect.Int8:
		return akInt8
	case reflect.Int16:
		return akInt16
	case reflect.Int32:
		return akInt32
	case reflect.Int64:
		return akInt64
	case reflect.Uint:
		return akUint
	case reflect.Uint8:
		return akUint8
	case reflect.Uint16:
		return akUint16
	case reflect.Uint32:
		return akUint32
	case reflect.Uint64:
		return akUint64
	case reflect.Uintptr:
		return akUintptr
	case reflect.Float32:
		return akFloat32
	case reflect.Float64:
		return akFloat64
	case reflect.Complex64:
		return akComplex64
	case reflect.Complex128:
		return akComplex128
	case reflect.String:
		return akBytes
	case reflect.UnsafePointer:
		return akUnsafePointer
	case reflect.Chan:
		return akChan
	case reflect.Interface:
		return akInterface
	case reflect.Ptr:
		return akPointer
	case reflect.Slice:
		return akSlice
	case reflect.Array:
		return akArray
	case reflect.Func:
		return akFunc
	case reflect.Map:
		return akMap
	case reflect.Struct:
		return akStruct
	}
	return akInvalid
}

func (t *_rawType) isNamed() bool {
	if t == nil || t.rt == nil {
		return false
	}
	return t.rt.Name() != ""
}

func (t *_rawType) underlying() *_rawType { return t }

func (t *_rawType) size() uintptr {
	if t == nil || t.rt == nil {
		return 0
	}
	return t.rt.Size()
}

func (t *_rawType) elem() *_rawType {
	if t == nil || t.rt == nil {
		return nil
	}
	return _rawTypeReflect(t.rt.Elem())
}

func (t *_rawType) numField() int32 {
	if t == nil || t.rt == nil || t.rt.Kind() != reflect.Struct {
		return 0
	}
	return int32(t.rt.NumField())
}

func (t *_rawType) fieldType(i int32) *_rawType {
	if t == nil || t.rt == nil || t.rt.Kind() != reflect.Struct {
		return nil
	}
	return _rawTypeReflect(t.rt.Field(int(i)).Type)
}

func (t *_rawType) fieldData(i int32) (flags uint8, offset uintptr, name []byte, tag []byte) {
	if t == nil || t.rt == nil || t.rt.Kind() != reflect.Struct {
		return
	}
	sf := t.rt.Field(int(i))
	if sf.Anonymous {
		flags |= _sfAnonymous
	}
	if sf.Tag != "" {
		flags |= _sfHasTag
	}
	if sf.PkgPath == "" {
		flags |= _sfExported
	}
	offset = sf.Offset
	name = []byte(sf.Name)
	tag = []byte(sf.Tag)
	return
}

func (t *_rawType) fieldOffset(i int32) uintptr {
	_, off, _, _ := t.fieldData(i)
	return off
}

func (t *_rawType) fieldTag(i int32) []byte {
	_, _, _, tag := t.fieldData(i)
	return tag
}

func (t *_rawType) fieldExported(i int32) bool {
	flags, _, _, _ := t.fieldData(i)
	return flags&_sfExported != 0
}

func (t *_rawType) fieldName(i int32) []byte {
	_, _, name, _ := t.fieldData(i)
	return name
}

func (t *_rawType) typeName() []byte {
	if t == nil || t.rt == nil {
		return nil
	}
	return []byte(t.rt.Name())
}

func zeroBytes(p unsafe.Pointer, n uintptr) {
	for i := uintptr(0); i < n; i++ {
		*(*byte)(unsafe.Add(p, i)) = 0
	}
}

func makeZero(a *runtime.Arena, t *_rawType) unsafe.Pointer {
	sz := t.size()
	p := runtime.ArenaAlloc(a, sz)
	zeroBytes(p, sz)
	return p
}

func arenaBytes(a *runtime.Arena, src []byte) (dst []byte) {
	n := len(src)
	if n == 0 {
		return nil
	}
	p := runtime.ArenaAlloc(a, uintptr(n))
	dst = unsafe.Slice((*byte)(p), n)
	copy(dst, src)
	return dst
}

func arenaInts(a *runtime.Arena, src []int32) (dst []int32) {
	n := len(src)
	if n <= 0 {
		return nil
	}
	p := runtime.ArenaAlloc(a, uintptr(n)*4)
	dst = unsafe.Slice((*int32)(p), n)
	copy(dst, src)
	return dst
}

func makeSliceOf(a *runtime.Arena, elemType *_rawType, length, capacity int32) unsafe.Pointer {
	elemSize := elemType.size()
	n := elemSize * uintptr(capacity)
	var dataPtr unsafe.Pointer
	if n > 0 {
		dataPtr = runtime.ArenaAlloc(a, n)
		zeroBytes(dataPtr, n)
	}
	hdr := (*_sliceHeader)(runtime.ArenaAlloc(a, unsafe.Sizeof(_sliceHeader{})))
	hdr.data = dataPtr
	hdr.len = length
	hdr.cap = capacity
	return unsafe.Pointer(hdr)
}

func sliceIndex(slicePtr unsafe.Pointer, elemType *_rawType, i int32) unsafe.Pointer {
	hdr := (*_sliceHeader)(slicePtr)
	return unsafe.Add(hdr.data, elemType.size()*uintptr(i))
}

func memcpy(dst, src unsafe.Pointer, n uintptr) {
	copy(unsafe.Slice((*byte)(dst), n), unsafe.Slice((*byte)(src), n))
}
