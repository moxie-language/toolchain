package jpeg

import (
	"moxieout/io"
	"moxieout/moxierun"
)

var maxCodeLength int32 = 16

var maxNCodes int32 = 256

var lutSize int32 = 8

type huffman struct {
	nCodes      int32
	lut         []uint16
	vals        []uint8
	minCodes    []int32
	maxCodes    []int32
	valsIndices []int32
}

func newHuffman() (out *huffman) {
	h := &huffman{lut: make([]uint16, 1<<lutSize), vals: make([]uint8, maxNCodes), minCodes: make([]int32, maxCodeLength), maxCodes: make([]int32, maxCodeLength), valsIndices: make([]int32, maxCodeLength)}
	_ = h
	return h
}

func errShortHuffmanData() (out *FormatError) {
	return newFormatError(moxierun.Lit("short Huffman data"))
}

func (d *decoder) ensureNBits(n int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).ensureNBits called on nil"))
	}

	var c byte
	_ = c
	var err error
	_ = err
	for {
		c, err = d.readByteStuffedByte()
		if err != nil {
			if err == io.ErrUnexpectedEOF {
				return errShortHuffmanData()
			}
			return err
		}
		d.bits.a = d.bits.a<<8 | uint32(c)
		d.bits.n += 8
		if d.bits.m == 0 {
			d.bits.m = 1 << 7
		} else {
			d.bits.m <<= 8
		}
		if d.bits.n >= n {
			break
		}
	}
	return nil
}

func (d *decoder) receiveExtend(t uint8) (out int32, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).receiveExtend called on nil"))
	}
	if d.bits.n < int32(t) {
		if err := d.ensureNBits(int32(t)); err != nil {
			return 0, err
		}
	}
	d.bits.n -= int32(t)
	d.bits.m >>= t
	s := int32(1) << t
	_ = s
	x := int32(d.bits.a>>uint8(d.bits.n)) & (s - 1)
	_ = x
	if x < s>>1 {
		x += ((-1) << t) + 1
	}
	return x, nil
}

func (d *decoder) processDHT(n int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).processDHT called on nil"))
	}

	var (
		tc       byte
		th       byte
		h        *huffman
		x, code  uint32
		base     uint8
		lutValue uint16
		c, index int32
	)
	_ = tc
	_ = th
	_ = h
	_ = x
	_ = code
	_ = base
	_ = lutValue
	_ = c
	_ = index

	nCodes := make([]int32, maxCodeLength)
	_ = nCodes
	for n > 0 {
		if n < 17 {
			return newFormatError(moxierun.Lit("DHT has wrong length"))
		}
		if err := d.readFullAt(d.tmp, 0, 17); err != nil {
			return err
		}
		tc = d.tmp[0] >> 4
		if tc > maxTc {
			return newFormatError(moxierun.Lit("bad Tc value"))
		}
		th = d.tmp[0] & 0x0f

		if th > maxTh || (d.baseline && th > 1) {
			return newFormatError(moxierun.Lit("bad Th value"))
		}
		h = &d.huff[tc][th]

		h.nCodes = 0
		for __moxie_i := range nCodes {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			nCodes[i] = int32(d.tmp[i+1])
			h.nCodes += nCodes[i]
		}
		if h.nCodes == 0 {
			return newFormatError(moxierun.Lit("Huffman table has zero length"))
		}
		if h.nCodes > maxNCodes {
			return newFormatError(moxierun.Lit("Huffman table has excessive length"))
		}
		n -= int32(h.nCodes) + 17
		if n < 0 {
			return newFormatError(moxierun.Lit("DHT has wrong length"))
		}
		if err := d.readFullAt(h.vals, 0, h.nCodes); err != nil {
			return err
		}

		for __moxie_i := range h.lut {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			h.lut[i] = 0
		}
		x, code = 0, 0
		for i := uint32(0); i < uint32(lutSize); i++ {
			code <<= 1
			for j := int32(0); j < nCodes[i]; j++ {

				base = uint8(code << (7 - i))
				lutValue = uint16(h.vals[x])<<8 | uint16(2+i)
				for k := uint8(0); k < uint8(1)<<uint32(7-i); k++ {
					h.lut[base|k] = lutValue
				}
				code++
				x++
			}
		}

		c, index = 0, 0
		for __moxie_i, nc := range nCodes {
			_ = __moxie_i
			_ = nc
			var i int32 = int32(__moxie_i)
			_ = i
			if nc == 0 {
				h.minCodes[i] = -1
				h.maxCodes[i] = -1
				h.valsIndices[i] = -1
			} else {
				h.minCodes[i] = c
				h.maxCodes[i] = c + nc - 1
				h.valsIndices[i] = index
				c += nc
				index += nc
			}
			c <<= 1
		}
	}
	return nil
}

func (d *decoder) decodeHuffman(h *huffman) (out uint8, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).decodeHuffman called on nil"))
	}
	if h.nCodes == 0 {
		return 0, newFormatError(moxierun.Lit("uninitialized Huffman table"))
	}
	if d.bits.n < 8 {
		if err := d.ensureNBits(8); err != nil {
			if !moxierun.BytesEqual([]byte(err.Error()), []byte(func() string {
				__moxie_recv := errMissingFF00()
				_ = __moxie_recv
				return __moxie_recv.String()
			}())) && !moxierun.BytesEqual([]byte(err.Error()), []byte(func() string {
				__moxie_recv := errShortHuffmanData()
				_ = __moxie_recv
				return __moxie_recv.String()
			}())) {
				return 0, err
			}

			if d.bytes.nUnreadable != 0 {
				d.unreadByteStuffedByte()
			}
			goto slowPath
		}
	}
	if v := h.lut[(d.bits.a>>uint32(d.bits.n-lutSize))&0xff]; v != 0 {
		n := (v & 0xff) - 1
		_ = n
		d.bits.n -= int32(n)
		d.bits.m >>= n
		return uint8(v >> 8), nil
	}
slowPath:
	for i, code := int32(0), int32(0); i < maxCodeLength; i++ {
		if d.bits.n == 0 {
			if err := d.ensureNBits(1); err != nil {
				return 0, err
			}
		}
		if d.bits.a&d.bits.m != 0 {
			code |= 1
		}
		d.bits.n--
		d.bits.m >>= 1
		if code <= h.maxCodes[i] {
			return h.vals[h.valsIndices[i]+code-h.minCodes[i]], nil
		}
		code <<= 1
	}
	return 0, newFormatError(moxierun.Lit("bad Huffman code"))
}

func (d *decoder) decodeBit() (out bool, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).decodeBit called on nil"))
	}
	if d.bits.n == 0 {
		if err := d.ensureNBits(1); err != nil {
			return false, err
		}
	}
	ret := d.bits.a&d.bits.m != 0
	_ = ret
	d.bits.n--
	d.bits.m >>= 1
	return ret, nil
}

func (d *decoder) decodeBits(n int32) (out uint32, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).decodeBits called on nil"))
	}
	if d.bits.n < n {
		if err := d.ensureNBits(n); err != nil {
			return 0, err
		}
	}
	ret := d.bits.a >> uint32(d.bits.n-n)
	_ = ret
	ret &= (1 << uint32(n)) - 1
	d.bits.n -= n
	d.bits.m >>= uint32(n)
	return ret, nil
}

//mxtogo:generated stringer
func (v huffman) String() string {
	return string(moxierun.Render(v))
}
