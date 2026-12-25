package syscall

import (
	"moxieout/moxierun"
	"unsafe"
)

func abiWindow(b []byte, off int32, n int32) (w []byte) {
	if off < 0 || n < 0 || int32(int32(len(b))) < off+n {
		return nil
	}
	p := unsafe.Add(unsafe.Pointer(unsafe.SliceData(b)), uintptr(off))
	_ = p
	return []byte(unsafe.Slice((*byte)(p), n))
}

func abiCString(w []byte) (s []byte) {
	for i := int32(0); i < int32(int32(len(w))); i++ {
		if w[i] == 0 {
			return []byte(moxierun.Reslice(w, int32(0), int32(i)))
		}
	}
	return []byte(w)
}

func abiBufferOf(b []byte) (p unsafe.Pointer) {
	if int32(len(b)) == 0 {
		return nil
	}
	return unsafe.Pointer(unsafe.SliceData(b))
}

func abiGet16(b []byte, off int32) (v uint16) {
	w := abiWindow(b, off, 2)
	_ = w
	if moxierun.BytesEqual(w, nil) {
		return 0
	}
	return *(*uint16)(unsafe.Pointer(&w[0]))
}

func abiPut16(b []byte, off int32, v uint16) {
	w := abiWindow(b, off, 2)
	_ = w
	if moxierun.BytesEqual(w, nil) {
		return
	}
	*(*uint16)(unsafe.Pointer(&w[0])) = v
}

func abiGet8(b []byte, off int32) (v uint8) {
	w := abiWindow(b, off, 1)
	_ = w
	if moxierun.BytesEqual(w, nil) {
		return 0
	}
	return w[0]
}

func abiPut8(b []byte, off int32, v uint8) {
	w := abiWindow(b, off, 1)
	_ = w
	if moxierun.BytesEqual(w, nil) {
		return
	}
	w[0] = v
}

func abiGet32(b []byte, off int32) (v uint32) {
	w := abiWindow(b, off, 4)
	_ = w
	if moxierun.BytesEqual(w, nil) {
		return 0
	}
	return *(*uint32)(unsafe.Pointer(&w[0]))
}

func abiPut32(b []byte, off int32, v uint32) {
	w := abiWindow(b, off, 4)
	_ = w
	if moxierun.BytesEqual(w, nil) {
		return
	}
	*(*uint32)(unsafe.Pointer(&w[0])) = v
}

func abiPutBytes(b []byte, off int32, src []byte) {
	w := abiWindow(b, off, int32(int32(len(src))))
	_ = w
	if moxierun.BytesEqual(w, nil) {
		return
	}
	copy(w, src)
}

type abiAddr4 struct {
	B0 byte
	B1 byte
	B2 byte
	B3 byte
}

func (a *abiAddr4) Set(b []byte) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*abiAddr4).Set called on nil"))
	}
	copy(a.bytes(), b)
}

func (a *abiAddr4) bytes() (b []byte) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*abiAddr4).bytes called on nil"))
	}
	return []byte(unsafe.Slice((*byte)(unsafe.Pointer(a)), 4))
}

type abiAddr16 struct {
	B0  byte
	B1  byte
	B2  byte
	B3  byte
	B4  byte
	B5  byte
	B6  byte
	B7  byte
	B8  byte
	B9  byte
	B10 byte
	B11 byte
	B12 byte
	B13 byte
	B14 byte
	B15 byte
}

func (a *abiAddr16) Set(b []byte) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*abiAddr16).Set called on nil"))
	}
	copy(a.bytes(), b)
}

func (a *abiAddr16) bytes() (b []byte) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*abiAddr16).bytes called on nil"))
	}
	return []byte(unsafe.Slice((*byte)(unsafe.Pointer(a)), 16))
}

//mxtogo:generated stringer
func (v abiAddr4) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v abiAddr16) String() string {
	return string(moxierun.Render(v))
}
