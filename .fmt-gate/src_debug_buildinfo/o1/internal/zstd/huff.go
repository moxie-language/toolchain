package zstd

import (
	"moxieout/io"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

var maxHuffmanBits int32 = 11

func (r *Reader) readHuff(data []byte, off int32, table []uint16) (tableBits int32, roff int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).readHuff called on nil"))
	}
	if off >= int32(len(data)) {
		return 0, 0, r.makeEOFError(off)
	}
	hdr := data[off]
	_ = hdr
	off++
	weights := make([]uint8, 256)
	_ = weights
	var count int32
	_ = count

	var pt *fseEntry
	_ = pt
	var v uint32
	_ = v
	var verr error
	_ = verr
	var b byte
	_ = b
	var cur uint32
	_ = cur
	var length uint32
	_ = length
	var tval uint16
	_ = tval
	var start uint32
	_ = start
	if hdr < 128 {

		if int32(len(r.fseScratch)) < 1<<6 {
			r.fseScratch = make([]fseEntry, 1<<6)
		}
		fseBits, noff, ferr := r.readFSE(data, off, 255, 6, r.fseScratch)
		_ = fseBits
		_ = noff
		_ = ferr
		if ferr != nil {
			return 0, 0, ferr
		}
		fseTable := r.fseScratch
		_ = fseTable
		if off+int32(hdr) > int32(len(data)) {
			return 0, 0, r.makeEOFError(off)
		}
		rbr, ferr := r.makeReverseBitReader(data, off+int32(hdr)-1, noff)
		_ = rbr
		_ = ferr
		if ferr != nil {
			return 0, 0, ferr
		}
		state1, ferr := rbr.val(uint8(fseBits))
		_ = state1
		_ = ferr
		if ferr != nil {
			return 0, 0, ferr
		}
		state2, ferr := rbr.val(uint8(fseBits))
		_ = state2
		_ = ferr
		if ferr != nil {
			return 0, 0, ferr
		}

		for {
			pt = &fseTable[state1]
			if !rbr.fetch(pt.bits) {
				if count >= 254 {
					return 0, 0, rbr.makeError(moxierun.Lit("Huffman count overflow"))
				}
				weights[count] = pt.sym
				weights[count+1] = fseTable[state2].sym
				count += 2
				break
			}
			v, verr = rbr.val(pt.bits)
			if verr != nil {
				return 0, 0, verr
			}
			state1 = uint32(pt.base) + v
			if count >= 255 {
				return 0, 0, rbr.makeError(moxierun.Lit("Huffman count overflow"))
			}
			weights[count] = pt.sym
			count++
			pt = &fseTable[state2]
			if !rbr.fetch(pt.bits) {
				if count >= 254 {
					return 0, 0, rbr.makeError(moxierun.Lit("Huffman count overflow"))
				}
				weights[count] = pt.sym
				weights[count+1] = fseTable[state1].sym
				count += 2
				break
			}
			v, verr = rbr.val(pt.bits)
			if verr != nil {
				return 0, 0, verr
			}
			state2 = uint32(pt.base) + v
			if count >= 255 {
				return 0, 0, rbr.makeError(moxierun.Lit("Huffman count overflow"))
			}
			weights[count] = pt.sym
			count++
		}
		off += int32(hdr)
	} else {

		count = int32(hdr) - 127
		if off+((count+1)/2) >= int32(len(data)) {
			return 0, 0, io.ErrUnexpectedEOF
		}
		for i := int32(0); i < count; i += 2 {
			b = data[off]
			off++
			weights[i] = b >> 4
			weights[i+1] = b & 0xf
		}
	}

	weightMark := make([]uint32, 13)
	_ = weightMark
	weightMask := uint32(0)
	_ = weightMask
	for _, w := range moxierun.Reslice(weights, int32(0), int32(count)) {
		_ = w
		if w > 12 {
			return 0, 0, r.makeError(off, moxierun.Lit("Huffman weight overflow"))
		}
		weightMark[w]++
		if w > 0 {
			weightMask += 1 << (w - 1)
		}
	}
	if weightMask == 0 {
		return 0, 0, r.makeError(off, moxierun.Lit("bad Huffman weights"))
	}
	tableBits = 32 - bits.LeadingZeros32(weightMask)
	if tableBits > maxHuffmanBits {
		return 0, 0, r.makeError(off, moxierun.Lit("bad Huffman weights"))
	}
	if int32(len(table)) < 1<<tableBits {
		return 0, 0, r.makeError(off, moxierun.Lit("Huffman table too small"))
	}

	left := (uint32(1) << tableBits) - weightMask
	_ = left
	if left == 0 {
		return 0, 0, r.makeError(off, moxierun.Lit("bad Huffman weights"))
	}
	highBit := 31 - bits.LeadingZeros32(left)
	_ = highBit
	if uint32(1)<<highBit != left {
		return 0, 0, r.makeError(off, moxierun.Lit("bad Huffman weights"))
	}
	if count >= 256 {
		return 0, 0, r.makeError(off, moxierun.Lit("Huffman weight overflow"))
	}
	weights[count] = uint8(highBit + 1)
	count++
	weightMark[highBit+1]++
	if weightMark[1] < 2 || weightMark[1]&1 != 0 {
		return 0, 0, r.makeError(off, moxierun.Lit("bad Huffman weights"))
	}

	next := uint32(0)
	_ = next
	for i := int32(0); i < tableBits; i++ {
		cur = next
		next += weightMark[i+1] << i
		weightMark[i+1] = cur
	}
	for __moxie_i, w := range moxierun.Reslice(weights, int32(0), int32(count)) {
		_ = __moxie_i
		_ = w
		var i int32 = int32(__moxie_i)
		_ = i
		if w == 0 {
			continue
		}
		length = uint32(1) << (w - 1)
		tval = uint16(i)<<8 | (uint16(tableBits) + 1 - uint16(w))
		start = weightMark[w]
		for j := uint32(0); j < length; j++ {
			table[start+j] = tval
		}
		weightMark[w] += length
	}
	return tableBits, off, nil
}
