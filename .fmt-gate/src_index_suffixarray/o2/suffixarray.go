package suffixarray

import (
	"moxieout/bytes"
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/math"
	"moxieout/moxierun"
)

var maxData32 int32 = math.MaxInt32

type Index struct {
	data []byte
	sa   ints
}

type ints struct {
	int32 []int32
	int64 []int64
}

func (a *ints) len() (out int32) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: suffixarray.(*ints).len called on nil"))
	}
	return int32(len(a.int32)) + int32(len(a.int64))
}

func (a *ints) get(i int32) (out int64) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: suffixarray.(*ints).get called on nil"))
	}
	if a.int32 != nil {
		return int64(a.int32[i])
	}
	return a.int64[i]
}

func (a *ints) set(i int32, v int64) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: suffixarray.(*ints).set called on nil"))
	}
	if a.int32 != nil {
		a.int32[i] = int32(v)
	} else {
		a.int64[i] = v
	}
}

func (a *ints) slice(i int32, j int32) (out ints) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: suffixarray.(*ints).slice called on nil"))
	}
	if a.int32 != nil {
		return ints{moxierun.Reslice(a.int32, int32(i), int32(j)), nil}
	}
	return ints{nil, moxierun.Reslice(a.int64, int32(i), int32(j))}
}

func New(data []byte) (out *Index) {
	ix := &Index{data: data}
	_ = ix
	if int32(len(data)) <= maxData32 {
		ix.sa.int32 = make([]int32, int32(len(data)))
		text_32(data, ix.sa.int32)
	} else {
		ix.sa.int64 = make([]int64, int32(len(data)))
		text_64(data, ix.sa.int64)
	}
	return ix
}

func writeInt(w io.Writer, buf []byte, x int32) (werr error) {
	binary.PutVarint(buf, int64(x))
	_, err := w.Write(moxierun.Reslice(buf, int32(0), int32(binary.MaxVarintLen64)))
	_ = err
	return err
}

func readInt(r io.Reader, buf []byte) (v int64, rerr error) {
	_, err := io.ReadFullIntoN(r, buf, 0, binary.MaxVarintLen64)
	_ = err
	x, _ := binary.Varint(buf)
	_ = x
	return x, err
}

func writeSlice(w io.Writer, buf []byte, data ints) (n int32, err error) {
	var p int32 = binary.MaxVarintLen64
	_ = p
	m := data.len()
	_ = m
	for ; n < m && p+binary.MaxVarintLen64 <= int32(len(buf)); n++ {
		p += binary.PutUvarint(moxierun.Reslice(buf, int32(p), int32(len(buf))), uint64(data.get(n)))
	}

	binary.PutVarint(buf, int64(p))

	_, err = w.Write(moxierun.Reslice(buf, int32(0), int32(p)))
	return n, err
}

var errTooBig error

func readSlice(r io.Reader, buf []byte, data ints) (n int32, err error) {

	var size64 int64
	_ = size64
	size64, err = readInt(r, buf)
	if err != nil {
		return n, err
	}
	if int64(int32(size64)) != size64 || int32(size64) < 0 {

		return 0, errTooBig
	}
	size := int32(size64)
	_ = size

	if _, err = io.ReadFullIntoN(r, buf, binary.MaxVarintLen64, size-binary.MaxVarintLen64); err != nil {
		return n, err
	}

	for p := int32(binary.MaxVarintLen64); p < size; n++ {
		x, w := binary.Uvarint(moxierun.Reslice(buf, int32(p), int32(len(buf))))
		_ = x
		_ = w
		data.set(n, int64(x))
		p += w
	}
	return n, err
}

var bufSize int32 = 16 << 10

func (x *Index) Read(r io.Reader) (rerr error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: suffixarray.(*Index).Read called on nil"))
	}

	buf := make([]byte, bufSize)
	_ = buf

	n64, err := readInt(r, buf)
	_ = n64
	_ = err
	if err != nil {
		return err
	}
	if int64(int32(n64)) != n64 || int32(n64) < 0 {
		return errTooBig
	}
	n := int32(n64)
	_ = n

	if 2*n < int32(cap(x.data)) || int32(cap(x.data)) < n || x.sa.int32 != nil && n > maxData32 || x.sa.int64 != nil && n <= maxData32 {

		x.data = make([]byte, n)
		x.sa.int32 = nil
		x.sa.int64 = nil
		if n <= maxData32 {
			x.sa.int32 = make([]int32, n)
		} else {
			x.sa.int64 = make([]int64, n)
		}
	} else {

		x.data = moxierun.Reslice(x.data, int32(0), int32(n))
		x.sa = x.sa.slice(0, n)
	}

	if _, rerr = io.ReadFull(r, x.data); rerr != nil {
		return rerr
	}

	sa := x.sa
	_ = sa
	for sa.len() > 0 {

		n, err = readSlice(r, buf, sa)
		if err != nil {
			return err
		}
		sa = sa.slice(n, sa.len())
	}
	return nil
}

func (x *Index) Write(w io.Writer) (werr error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: suffixarray.(*Index).Write called on nil"))
	}

	buf := make([]byte, bufSize)
	_ = buf

	if err := writeInt(w, buf, int32(len(x.data))); err != nil {
		return err
	}

	if _, err := w.Write(x.data); err != nil {
		return err
	}

	sa := x.sa
	_ = sa
	for sa.len() > 0 {
		n, err := writeSlice(w, buf, sa)
		_ = n
		_ = err
		if err != nil {
			return err
		}
		sa = sa.slice(n, sa.len())
	}
	return nil
}

func (x *Index) Bytes() (out []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: suffixarray.(*Index).Bytes called on nil"))
	}
	return []byte(x.data)
}

func (x *Index) at(i int32) (out []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: suffixarray.(*Index).at called on nil"))
	}
	return []byte(moxierun.Reslice(x.data, int32(x.sa.get(i)), int32(len(x.data))))
}

func (x *Index) lookupAll(s []byte) (out ints) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: suffixarray.(*Index).lookupAll called on nil"))
	}

	lo, hi := int32(0), x.sa.len()
	_ = lo
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if bytes.Compare(x.at(mid), s) >= 0 {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	i := lo
	_ = i

	lo, hi = 0, x.sa.len()-i
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if !bytes.HasPrefix(x.at(mid+i), s) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	j := i + lo
	_ = j
	return x.sa.slice(i, j)
}

func (x *Index) Lookup(s []byte, n int32) (result []int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: suffixarray.(*Index).Lookup called on nil"))
	}
	if int32(len(s)) > 0 && n != 0 {
		matches := x.lookupAll(s)
		_ = matches
		count := matches.len()
		_ = count
		if n < 0 || count < n {
			n = count
		}

		if n > 0 {
			result = make([]int32, n)
			if matches.int32 != nil {
				for __moxie_i := range result {
					_ = __moxie_i
					var i int32 = int32(__moxie_i)
					_ = i
					result[i] = int32(matches.int32[i])
				}
			} else {
				for __moxie_i := range result {
					_ = __moxie_i
					var i int32 = int32(__moxie_i)
					_ = i
					result[i] = int32(matches.int64[i])
				}
			}
		}
	}
	return
}

func init() { errTooBig = errors.New(moxierun.Lit("suffixarray: data too large")) }

//mxtogo:generated stringer
func (v Index) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ints) String() string {
	return string(moxierun.Render(v))
}
