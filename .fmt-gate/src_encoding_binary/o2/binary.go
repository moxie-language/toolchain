package binary

import (
	"moxieout/errors"
	"moxieout/io"
	"moxieout/math"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

var errBufferTooSmall error

type ByteOrder interface {
	Uint16([]byte) uint16
	Uint32([]byte) uint32
	Uint64([]byte) uint64
	Uint16At([]byte, int32) uint16
	Uint32At([]byte, int32) uint32
	Uint64At([]byte, int32) uint64
	PutUint16([]byte, uint16)
	PutUint32([]byte, uint32)
	PutUint64([]byte, uint64)
	PutUint16At([]byte, int32, uint16)
	PutUint32At([]byte, int32, uint32)
	PutUint64At([]byte, int32, uint64)
	String() string
}

type AppendByteOrder interface {
	AppendUint16([]byte, uint16) []byte
	AppendUint32([]byte, uint32) []byte
	AppendUint64([]byte, uint64) []byte
	String() string
}

var littleEndianInst *littleEndian

var bigEndianInst *bigEndian

func init() {
	littleEndianInst = &littleEndian{}
	bigEndianInst = &bigEndian{}
	errBufferTooSmall = errors.New(moxierun.Lit("buffer too small"))
	errOverflow = errors.New(moxierun.Lit("binary: varint overflows a 64-bit integer"))
}

func LittleEndian() (le *littleEndian) { return littleEndianInst }

func BigEndian() (be *bigEndian) { return bigEndianInst }

type littleEndian struct {
}

func (l littleEndian) Uint16(b []byte) (out uint16) {
	_ = b[1]
	return uint16(b[0]) | uint16(b[1])<<8
}

func (l littleEndian) PutUint16(b []byte, v uint16) {
	_ = b[1]
	b[0] = byte(v)
	b[1] = byte(v >> 8)
}

func (l littleEndian) AppendUint16(b []byte, v uint16) (out []byte) {
	return []byte(moxierun.Push(b, byte(v), byte(v>>8)))
}

func (l littleEndian) Uint32(b []byte) (out uint32) {
	_ = b[3]
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

func (l littleEndian) Uint16At(b []byte, off int32) (out uint16) {
	return uint16(b[off]) | uint16(b[off+1])<<8
}

func (l littleEndian) Uint32At(b []byte, off int32) (out uint32) {
	return uint32(b[off]) | uint32(b[off+1])<<8 | uint32(b[off+2])<<16 | uint32(b[off+3])<<24
}

func (l littleEndian) Uint64At(b []byte, off int32) (out uint64) {
	return uint64(b[off]) | uint64(b[off+1])<<8 | uint64(b[off+2])<<16 | uint64(b[off+3])<<24 | uint64(b[off+4])<<32 | uint64(b[off+5])<<40 | uint64(b[off+6])<<48 | uint64(b[off+7])<<56
}

func (l littleEndian) PutUint32(b []byte, v uint32) {
	_ = b[3]
	b[0] = byte(v)
	b[1] = byte(v >> 8)
	b[2] = byte(v >> 16)
	b[3] = byte(v >> 24)
}

func (l littleEndian) AppendUint32(b []byte, v uint32) (out []byte) {
	return []byte(moxierun.Push(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24)))
}

func (l littleEndian) Uint64(b []byte) (out uint64) {
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 | uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

func (l littleEndian) PutUint64(b []byte, v uint64) {
	_ = b[7]
	b[0] = byte(v)
	b[1] = byte(v >> 8)
	b[2] = byte(v >> 16)
	b[3] = byte(v >> 24)
	b[4] = byte(v >> 32)
	b[5] = byte(v >> 40)
	b[6] = byte(v >> 48)
	b[7] = byte(v >> 56)
}

func (l littleEndian) AppendUint64(b []byte, v uint64) (out []byte) {
	return []byte(moxierun.Push(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24), byte(v>>32), byte(v>>40), byte(v>>48), byte(v>>56)))
}

func (l littleEndian) String() (s string) { return string(moxierun.Lit("LittleEndian")) }

func (l littleEndian) GoString() (out []byte) {
	return moxierun.Lit("binary.LittleEndian()")
}

type bigEndian struct {
}

func (b bigEndian) Uint16(bin []byte) (out uint16) {
	_ = bin[1]
	return uint16(bin[1]) | uint16(bin[0])<<8
}

func (b bigEndian) PutUint16(bin []byte, v uint16) {
	_ = bin[1]
	bin[0] = byte(v >> 8)
	bin[1] = byte(v)
}

func (b bigEndian) AppendUint16(bin []byte, v uint16) (out []byte) {
	return []byte(moxierun.Push(bin, byte(v>>8), byte(v)))
}

func (b bigEndian) Uint32(bin []byte) (out uint32) {
	_ = bin[3]
	return uint32(bin[3]) | uint32(bin[2])<<8 | uint32(bin[1])<<16 | uint32(bin[0])<<24
}

func (b bigEndian) Uint16At(bin []byte, off int32) (out uint16) {
	return uint16(bin[off+1]) | uint16(bin[off])<<8
}

func (b bigEndian) Uint32At(bin []byte, off int32) (out uint32) {
	return uint32(bin[off+3]) | uint32(bin[off+2])<<8 | uint32(bin[off+1])<<16 | uint32(bin[off])<<24
}

func (b bigEndian) Uint64At(bin []byte, off int32) (out uint64) {
	return uint64(bin[off+7]) | uint64(bin[off+6])<<8 | uint64(bin[off+5])<<16 | uint64(bin[off+4])<<24 | uint64(bin[off+3])<<32 | uint64(bin[off+2])<<40 | uint64(bin[off+1])<<48 | uint64(bin[off])<<56
}

func (b bigEndian) PutUint32(bin []byte, v uint32) {
	_ = bin[3]
	bin[0] = byte(v >> 24)
	bin[1] = byte(v >> 16)
	bin[2] = byte(v >> 8)
	bin[3] = byte(v)
}

func (b bigEndian) AppendUint32(bin []byte, v uint32) (out []byte) {
	return []byte(moxierun.Push(bin, byte(v>>24), byte(v>>16), byte(v>>8), byte(v)))
}

func (b bigEndian) Uint64(bin []byte) (out uint64) {
	_ = bin[7]
	return uint64(bin[7]) | uint64(bin[6])<<8 | uint64(bin[5])<<16 | uint64(bin[4])<<24 | uint64(bin[3])<<32 | uint64(bin[2])<<40 | uint64(bin[1])<<48 | uint64(bin[0])<<56
}

func (b bigEndian) PutUint64(bin []byte, v uint64) {
	_ = bin[7]
	bin[0] = byte(v >> 56)
	bin[1] = byte(v >> 48)
	bin[2] = byte(v >> 40)
	bin[3] = byte(v >> 32)
	bin[4] = byte(v >> 24)
	bin[5] = byte(v >> 16)
	bin[6] = byte(v >> 8)
	bin[7] = byte(v)
}

func (b bigEndian) AppendUint64(bin []byte, v uint64) (out []byte) {
	return []byte(moxierun.Push(bin, byte(v>>56), byte(v>>48), byte(v>>40), byte(v>>32), byte(v>>24), byte(v>>16), byte(v>>8), byte(v)))
}

func (l littleEndian) PutUint16At(b []byte, off int32, v uint16) {
	b[off] = byte(v)
	b[off+1] = byte(v >> 8)
}

func (l littleEndian) PutUint32At(b []byte, off int32, v uint32) {
	b[off] = byte(v)
	b[off+1] = byte(v >> 8)
	b[off+2] = byte(v >> 16)
	b[off+3] = byte(v >> 24)
}

func (l littleEndian) PutUint64At(b []byte, off int32, v uint64) {
	b[off] = byte(v)
	b[off+1] = byte(v >> 8)
	b[off+2] = byte(v >> 16)
	b[off+3] = byte(v >> 24)
	b[off+4] = byte(v >> 32)
	b[off+5] = byte(v >> 40)
	b[off+6] = byte(v >> 48)
	b[off+7] = byte(v >> 56)
}

func (b bigEndian) PutUint16At(bin []byte, off int32, v uint16) {
	bin[off] = byte(v >> 8)
	bin[off+1] = byte(v)
}

func (b bigEndian) PutUint32At(bin []byte, off int32, v uint32) {
	bin[off] = byte(v >> 24)
	bin[off+1] = byte(v >> 16)
	bin[off+2] = byte(v >> 8)
	bin[off+3] = byte(v)
}

func (b bigEndian) PutUint64At(bin []byte, off int32, v uint64) {
	bin[off] = byte(v >> 56)
	bin[off+1] = byte(v >> 48)
	bin[off+2] = byte(v >> 40)
	bin[off+3] = byte(v >> 32)
	bin[off+4] = byte(v >> 24)
	bin[off+5] = byte(v >> 16)
	bin[off+6] = byte(v >> 8)
	bin[off+7] = byte(v)
}

func (b bigEndian) String() (s string) { return string(moxierun.Lit("BigEndian")) }

func (b bigEndian) GoString() (out []byte) { return moxierun.Lit("binary.BigEndian()") }

func (n nativeEndian) String() (s string) { return string(moxierun.Lit("NativeEndian")) }

func (n *nativeEndian) GoString() (out []byte) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: binary.(*nativeEndian).GoString called on nil"))
	}
	return moxierun.Lit("binary.NativeEndian()")
}

func Read(r io.Reader, order ByteOrder, typ unsafe.Pointer, data unsafe.Pointer) (rerr error) {
	t := (*runtime.RawType)(typ)
	_ = t
	n := valueSize(t, data)
	_ = n
	if n < 0 {
		return errors.New(moxierun.Lit("binary.Read: unsupported type"))
	}
	bs := make([]byte, n)
	_ = bs
	if _, err := io.ReadFull(r, bs); err != nil {
		return err
	}
	d := decoder{off: 0, order: order}
	_ = d
	d.value(bs, t, data)
	return nil
}

func Decode(buf []byte, order ByteOrder, typ unsafe.Pointer, data unsafe.Pointer) (out int32, derr error) {
	t := (*runtime.RawType)(typ)
	_ = t
	n := valueSize(t, data)
	_ = n
	if n < 0 {
		return 0, errors.New(moxierun.Lit("binary.Decode: unsupported type"))
	}
	if int32(int32(len(buf))) < n {
		return 0, errBufferTooSmall
	}
	d := decoder{off: 0, order: order}
	_ = d
	d.value(buf, t, data)
	return n, nil
}

func Write(w io.Writer, order ByteOrder, typ unsafe.Pointer, data unsafe.Pointer) (werr error) {
	t := (*runtime.RawType)(typ)
	_ = t
	n := valueSize(t, data)
	_ = n
	if n < 0 {
		return errors.New(moxierun.Lit("binary.Write: unsupported type"))
	}
	bs := make([]byte, n)
	_ = bs
	e := encoder{off: 0, order: order}
	_ = e
	e.value(bs, t, data)
	_, err := w.Write(bs)
	_ = err
	return err
}

func Encode(buf []byte, order ByteOrder, typ unsafe.Pointer, data unsafe.Pointer) (out int32, derr error) {
	t := (*runtime.RawType)(typ)
	_ = t
	n := valueSize(t, data)
	_ = n
	if n < 0 {
		return 0, errors.New(moxierun.Lit("binary.Encode: unsupported type"))
	}
	if int32(int32(len(buf))) < n {
		return 0, errBufferTooSmall
	}
	e := encoder{off: 0, order: order}
	_ = e
	e.value(buf, t, data)
	return n, nil
}

func Append(buf []byte, order ByteOrder, typ unsafe.Pointer, data unsafe.Pointer) (res []byte, derr error) {
	t := (*runtime.RawType)(typ)
	_ = t
	n := valueSize(t, data)
	_ = n
	if n < 0 {
		return []byte(buf), errors.New(moxierun.Lit("binary.Append: unsupported type"))
	}
	bs := make([]byte, n)
	_ = bs
	e := encoder{off: 0, order: order}
	_ = e
	e.value(bs, t, data)
	out := make([]byte, int32(int32(len(buf)))+n)
	_ = out
	copy(out, buf)
	mxutil.CopyAt(out, int32(int32(len(buf))), bs)
	return []byte(out), nil
}

func Size(typ unsafe.Pointer, data unsafe.Pointer) (out int32) {
	return valueSize((*runtime.RawType)(typ), data)
}

func valueSize(typ *runtime.RawType, data unsafe.Pointer) (out int32) {
	if typ.MinLen() == typ.MaxLen() {
		return int32(typ.MinLen())
	}
	if typ.Kind() == runtime.KindSlice {
		es := typ.Elem()
		_ = es
		if es.MinLen() != es.MaxLen() {
			return -1
		}
		sl := *(*sliceHeader)(data)
		_ = sl
		return int32(sl.length) * int32(es.MinLen())
	}
	return -1
}

type sliceHeader struct {
	ptr    *byte
	length uintptr
	cap    uintptr
}

type decoder struct {
	off   int32
	order ByteOrder
}

func (d *decoder) value(bs []byte, typ *runtime.RawType, ptr unsafe.Pointer) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: binary.(*decoder).value called on nil"))
	}
	switch typ.Kind() {
	case runtime.Bool:
		*(*bool)(ptr) = bs[d.off] != 0
		d.off++
	case runtime.Int8, runtime.Uint8:
		*(*uint8)(ptr) = bs[d.off]
		d.off++
	case runtime.Int16, runtime.Uint16:
		v := d.order.Uint16(moxierun.Reslice(bs, int32(d.off), int32(len(bs))))
		d.off += 2
		if typ.Kind() == runtime.Int16 {
			*(*int16)(ptr) = int16(v)
		} else {
			*(*uint16)(ptr) = v
		}
	case runtime.Int32, runtime.Uint32, runtime.Float32:
		v := d.order.Uint32(moxierun.Reslice(bs, int32(d.off), int32(len(bs))))
		d.off += 4
		switch typ.Kind() {
		case runtime.Int32:
			*(*int32)(ptr) = int32(v)
		case runtime.Uint32:
			*(*uint32)(ptr) = v
		default:
			*(*float32)(ptr) = math.Float32frombits(v)
		}
	case runtime.Int64, runtime.Uint64, runtime.Float64:
		v := d.order.Uint64(moxierun.Reslice(bs, int32(d.off), int32(len(bs))))
		d.off += 8
		switch typ.Kind() {
		case runtime.Int64:
			*(*int64)(ptr) = int64(v)
		case runtime.Uint64:
			*(*uint64)(ptr) = v
		default:
			*(*float64)(ptr) = math.Float64frombits(v)
		}
	case runtime.KindStruct:
		nf := typ.NumField()
		for i := int32(0); i < nf; i++ {
			d.value(bs, typ.StructFieldType(i), unsafe.Add(ptr, typ.StructFieldOffset(i)))
		}
	case runtime.KindArray:
		elem := typ.Elem()
		esz := uintptr(elem.Size())
		for i := int32(0); i < typ.ArrayLen(); i++ {
			d.value(bs, elem, unsafe.Add(ptr, uintptr(i)*esz))
		}
	case runtime.KindSlice:
		sl := (*sliceHeader)(ptr)
		elem := typ.Elem()
		esz := uintptr(elem.Size())
		if sl.ptr == nil && sl.cap > 0 {
			back := make([]byte, int32(sl.cap*esz))
			_ = back
			sl.ptr = (*byte)(unsafe.Pointer(&back[0]))
		}
		for i := int32(0); i < int32(sl.length); i++ {
			d.value(bs, elem, unsafe.Add(unsafe.Pointer(sl.ptr), uintptr(i)*esz))
		}
	default:
		moxierun.Fatal(moxierun.Lit("binary: unsupported type in decode"))
	}
}

type encoder struct {
	off   int32
	order ByteOrder
}

func (e *encoder) value(bs []byte, typ *runtime.RawType, ptr unsafe.Pointer) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: binary.(*encoder).value called on nil"))
	}
	switch typ.Kind() {
	case runtime.Bool:
		if *(*bool)(ptr) {
			bs[e.off] = 1
		} else {
			bs[e.off] = 0
		}
		e.off++
	case runtime.Int8, runtime.Uint8:
		bs[e.off] = *(*uint8)(ptr)
		e.off++
	case runtime.Int16, runtime.Uint16:
		e.order.PutUint16At(bs, e.off, *(*uint16)(ptr))
		e.off += 2
	case runtime.Int32, runtime.Uint32, runtime.Float32:
		e.order.PutUint32At(bs, e.off, *(*uint32)(ptr))
		e.off += 4
	case runtime.Int64, runtime.Uint64, runtime.Float64:
		e.order.PutUint64At(bs, e.off, *(*uint64)(ptr))
		e.off += 8
	case runtime.KindStruct:
		nf := typ.NumField()
		for i := int32(0); i < nf; i++ {
			e.value(bs, typ.StructFieldType(i), unsafe.Add(ptr, typ.StructFieldOffset(i)))
		}
	case runtime.KindArray:
		elem := typ.Elem()
		esz := uintptr(elem.Size())
		for i := int32(0); i < typ.ArrayLen(); i++ {
			e.value(bs, elem, unsafe.Add(ptr, uintptr(i)*esz))
		}
	case runtime.KindSlice:
		sl := (*sliceHeader)(ptr)
		elem := typ.Elem()
		esz := uintptr(elem.Size())
		for i := int32(0); i < int32(sl.length); i++ {
			e.value(bs, elem, unsafe.Add(unsafe.Pointer(sl.ptr), uintptr(i)*esz))
		}
	default:
		moxierun.Fatal(moxierun.Lit("binary: unsupported type in encode"))
	}
}

//mxtogo:generated stringer
func (v sliceHeader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v decoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v encoder) String() string {
	return string(moxierun.Render(v))
}
