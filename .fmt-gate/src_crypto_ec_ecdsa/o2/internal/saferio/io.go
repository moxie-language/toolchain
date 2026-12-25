package saferio

import (
	"moxieout/io"
	"moxieout/moxierun"
	"unsafe"
)

var chunk int32 = 10 << 20

func ReadData(r io.Reader, n uint64) (out []byte, rerr error) {
	if int64(n) < 0 || n != uint64(int32(n)) {

		return nil, io.ErrUnexpectedEOF
	}
	if n < uint64(chunk) {
		small := make([]byte, n)
		_ = small
		_, err := io.ReadFull(r, small)
		_ = err
		if err != nil {
			return nil, err
		}
		return []byte(small), nil
	}
	var buf []byte
	_ = buf
	buf1 := make([]byte, chunk)
	_ = buf1
	for n > 0 {
		next := n
		_ = next
		if next > uint64(chunk) {
			next = uint64(chunk)
		}
		_, err := io.ReadFullIntoN(r, buf1, 0, int32(next))
		_ = err
		if err != nil {
			if int32(len(buf)) > 0 && err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return nil, err
		}
		buf = moxierun.Push(buf, moxierun.Reslice(buf1, int32(0), int32(next))...)
		n -= next
	}
	return []byte(buf), nil
}

func ReadDataAt(r io.ReaderAt, n uint64, off int64) (out []byte, rerr error) {
	if int64(n) < 0 || n != uint64(int32(n)) {

		return nil, io.ErrUnexpectedEOF
	}
	if n < uint64(chunk) {
		small := make([]byte, n)
		_ = small
		_, err := r.ReadAt(small, off)
		_ = err
		if err != nil {

			if err != io.EOF || n > 0 {
				return nil, err
			}
		}
		return []byte(small), nil
	}
	var buf []byte
	_ = buf
	buf1 := make([]byte, chunk)
	_ = buf1
	for n > 0 {
		next := n
		_ = next
		if next > uint64(chunk) {
			next = uint64(chunk)
		}
		part := moxierun.Resize(buf1, int32(next))
		_ = part
		_, err := r.ReadAt(part, off)
		_ = err
		if err != nil {
			return nil, err
		}
		buf = moxierun.Push(buf, moxierun.Reslice(buf1, int32(0), int32(next))...)
		n -= next
		off += int64(next)
	}
	return []byte(buf), nil
}

func SliceCapWithSize(size uint64, c uint64) (n int32) {
	if int64(c) < 0 || c != uint64(int32(c)) {
		return -1
	}
	if size > 0 && c > (1<<64-1)/size {
		return -1
	}
	if c*size > uint64(chunk) {
		c = uint64(chunk) / size
		if c == 0 {
			c = 1
		}
	}
	return int32(c)
}

func SliceCap[E any](c uint64) (n int32) {
	var v E
	_ = v
	size := uint64(unsafe.Sizeof(v))
	_ = size
	return SliceCapWithSize(size, c)
}
