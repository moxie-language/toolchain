package zstd

import (
	"moxieout/encoding/binary"
	"moxieout/moxierun"
)

func (r *Reader) readLiterals(data []byte, off int32, outbuf []byte) (noff int32, out []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).readLiterals called on nil"))
	}
	if off >= int32(len(data)) {
		return 0, nil, r.makeEOFError(off)
	}

	hdr := data[off]
	_ = hdr
	off++
	if (hdr&3) == 0 || (hdr&3) == 1 {
		return r.readRawRLELiterals(data, off, hdr, outbuf)
	} else {
		return r.readHuffLiterals(data, off, hdr, outbuf)
	}
	panic("moxie: unreachable")
}

func (r *Reader) readRawRLELiterals(data []byte, off int32, hdr byte, outbuf []byte) (noff int32, out []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).readRawRLELiterals called on nil"))
	}
	raw := (hdr & 3) == 0
	_ = raw
	var regeneratedSize int32
	_ = regeneratedSize
	switch (hdr >> 2) & 3 {
	case 0, 2:
		regeneratedSize = int32(hdr >> 3)
	case 1:
		if off >= int32(len(data)) {
			return 0, nil, r.makeEOFError(off)
		}
		regeneratedSize = int32(hdr>>4) + (int32(data[off]) << 4)
		off++
	case 3:
		if off+1 >= int32(len(data)) {
			return 0, nil, r.makeEOFError(off)
		}
		regeneratedSize = int32(hdr>>4) + (int32(data[off]) << 4) + (int32(data[off+1]) << 12)
		off += 2
	}

	if regeneratedSize > 128<<10 {
		return 0, nil, r.makeError(off, moxierun.Lit("literal size too large"))
	}
	if raw {

		if off+regeneratedSize > int32(len(data)) {
			return 0, nil, r.makeError(off, moxierun.Lit("raw literal size too large"))
		}
		outbuf = moxierun.Push(outbuf, moxierun.Reslice(data, int32(off), int32(off+regeneratedSize))...)
		off += regeneratedSize
	} else {

		if off >= int32(len(data)) {
			return 0, nil, r.makeError(off, moxierun.Lit("RLE literal missing"))
		}
		rle := data[off]
		_ = rle
		off++
		for i := int32(0); i < regeneratedSize; i++ {
			outbuf = moxierun.Push(outbuf, rle)
		}
	}
	return off, []byte(outbuf), nil
}

func (r *Reader) readHuffLiterals(data []byte, off int32, hdr byte, outbuf []byte) (noff int32, out []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).readHuffLiterals called on nil"))
	}
	var (
		regeneratedSize int32
		compressedSize  int32
		streams         int32
	)
	_ = regeneratedSize
	_ = compressedSize
	_ = streams

	switch (hdr >> 2) & 3 {
	case 0, 1:
		if off+1 >= int32(len(data)) {
			return 0, nil, r.makeEOFError(off)
		}
		regeneratedSize = (int32(hdr) >> 4) | ((int32(data[off]) & 0x3f) << 4)
		compressedSize = (int32(data[off]) >> 6) | (int32(data[off+1]) << 2)
		off += 2
		if ((hdr >> 2) & 3) == 0 {
			streams = 1
		} else {
			streams = 4
		}
	case 2:
		if off+2 >= int32(len(data)) {
			return 0, nil, r.makeEOFError(off)
		}
		regeneratedSize = (int32(hdr) >> 4) | (int32(data[off]) << 4) | ((int32(data[off+1]) & 3) << 12)
		compressedSize = (int32(data[off+1]) >> 2) | (int32(data[off+2]) << 6)
		off += 3
		streams = 4
	case 3:
		if off+3 >= int32(len(data)) {
			return 0, nil, r.makeEOFError(off)
		}
		regeneratedSize = (int32(hdr) >> 4) | (int32(data[off]) << 4) | ((int32(data[off+1]) & 0x3f) << 12)
		compressedSize = (int32(data[off+1]) >> 6) | (int32(data[off+2]) << 2) | (int32(data[off+3]) << 10)
		off += 4
		streams = 4
	}

	if regeneratedSize > 128<<10 {
		return 0, nil, r.makeError(off, moxierun.Lit("literal size too large"))
	}
	roff := off + compressedSize
	_ = roff
	if roff > int32(len(data)) || roff < 0 {
		return 0, nil, r.makeEOFError(off)
	}
	totalStreamsSize := compressedSize
	_ = totalStreamsSize
	if (hdr & 3) == 2 {

		if int32(len(r.huffmanTable)) < 1<<maxHuffmanBits {
			r.huffmanTable = make([]uint16, 1<<maxHuffmanBits)
		}
		huffmanTableBits, hoff, herr := r.readHuff(data, off, r.huffmanTable)
		_ = huffmanTableBits
		_ = hoff
		_ = herr
		if herr != nil {
			return 0, nil, herr
		}
		r.huffmanTableBits = huffmanTableBits
		if totalStreamsSize < hoff-off {
			return 0, nil, r.makeError(off, moxierun.Lit("Huffman table too big"))
		}
		totalStreamsSize -= hoff - off
		off = hoff
	} else {

		if r.huffmanTableBits == 0 {
			return 0, nil, r.makeError(off, moxierun.Lit("missing literals Huffman tree"))
		}
	}

	var err error
	_ = err
	if streams == 1 {
		outbuf, err = r.readLiteralsOneStream(data, off, totalStreamsSize, regeneratedSize, outbuf)
	} else {
		outbuf, err = r.readLiteralsFourStreams(data, off, totalStreamsSize, regeneratedSize, outbuf)
	}
	if err != nil {
		return 0, nil, err
	}
	return roff, []byte(outbuf), nil
}

func (r *Reader) readLiteralsOneStream(data []byte, off int32, compressedSize int32, regeneratedSize int32, outbuf []byte) (out []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).readLiteralsOneStream called on nil"))
	}

	rbr, err := r.makeReverseBitReader(data, off+compressedSize-1, off-2)
	_ = rbr
	_ = err
	if err != nil {
		return nil, err
	}
	huffTable := r.huffmanTable
	_ = huffTable
	huffBits := uint32(r.huffmanTableBits)
	_ = huffBits
	huffMask := (uint32(1) << huffBits) - 1
	_ = huffMask
	for i := int32(0); i < regeneratedSize; i++ {
		if !rbr.fetch(uint8(huffBits)) {
			return nil, rbr.makeError(moxierun.Lit("literals Huffman stream out of bits"))
		}
		var t uint16
		_ = t
		idx := (rbr.bits >> (rbr.cnt - huffBits)) & huffMask
		_ = idx
		t = huffTable[idx]
		outbuf = moxierun.Push(outbuf, byte(t>>8))
		rbr.cnt -= uint32(t & 0xff)
	}
	return []byte(outbuf), nil
}

func (r *Reader) readLiteralsFourStreams(data []byte, off int32, totalStreamsSize int32, regeneratedSize int32, outbuf []byte) (out []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).readLiteralsFourStreams called on nil"))
	}

	if off+5 >= int32(len(data)) {
		return nil, r.makeEOFError(off)
	}
	if totalStreamsSize < 6 {
		return nil, r.makeError(off, moxierun.Lit("total streams size too small for jump table"))
	}

	regeneratedStreamSize := (regeneratedSize + 3) / 4
	_ = regeneratedStreamSize
	if regeneratedSize < regeneratedStreamSize*3 {
		return nil, r.makeError(off, moxierun.Lit("regenerated size too small to decode streams"))
	}
	streamSize1 := func() uint16 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint16(moxierun.Reslice(data, int32(off), int32(len(data))))
	}()
	_ = streamSize1
	streamSize2 := func() uint16 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint16(moxierun.Reslice(data, int32(off+2), int32(len(data))))
	}()
	_ = streamSize2
	streamSize3 := func() uint16 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint16(moxierun.Reslice(data, int32(off+4), int32(len(data))))
	}()
	_ = streamSize3
	off += 6
	tot := uint64(streamSize1) + uint64(streamSize2) + uint64(streamSize3)
	_ = tot
	if tot > uint64(totalStreamsSize)-6 {
		return nil, r.makeEOFError(off)
	}
	streamSize4 := uint32(totalStreamsSize) - 6 - uint32(tot)
	_ = streamSize4
	off--
	off1 := off + int32(streamSize1)
	_ = off1
	start1 := off + 1
	_ = start1
	off2 := off1 + int32(streamSize2)
	_ = off2
	start2 := off1 + 1
	_ = start2
	off3 := off2 + int32(streamSize3)
	_ = off3
	start3 := off2 + 1
	_ = start3
	off4 := off3 + int32(streamSize4)
	_ = off4
	start4 := off3 + 1
	_ = start4

	rbr1, err := r.makeReverseBitReader(data, off1, start1-2)
	_ = rbr1
	_ = err
	if err != nil {
		return nil, err
	}
	rbr2, err := r.makeReverseBitReader(data, off2, start2-2)
	_ = rbr2
	_ = err
	if err != nil {
		return nil, err
	}
	rbr3, err := r.makeReverseBitReader(data, off3, start3-2)
	_ = rbr3
	_ = err
	if err != nil {
		return nil, err
	}
	rbr4, err := r.makeReverseBitReader(data, off4, start4-2)
	_ = rbr4
	_ = err
	if err != nil {
		return nil, err
	}
	var out1 int32 = int32(len(outbuf))
	_ = out1
	var out2 int32 = out1 + regeneratedStreamSize
	_ = out2
	var out3 int32 = out2 + regeneratedStreamSize
	_ = out3
	var out4 int32 = out3 + regeneratedStreamSize
	_ = out4
	regeneratedStreamSize4 := regeneratedSize - regeneratedStreamSize*3
	_ = regeneratedStreamSize4
	outbuf = moxierun.Push(outbuf, make([]byte, regeneratedSize)...)
	huffTable := r.huffmanTable
	_ = huffTable
	huffBits := uint32(r.huffmanTableBits)
	_ = huffBits
	huffMask := (uint32(1) << huffBits) - 1
	_ = huffMask
	for i := int32(0); i < regeneratedStreamSize; i++ {
		use4 := i < regeneratedStreamSize4
		_ = use4
		t1, herr := fetchHuff(&rbr1, huffTable, huffBits, huffMask)
		_ = t1
		_ = herr
		if herr != nil {
			return nil, herr
		}
		t2, herr := fetchHuff(&rbr2, huffTable, huffBits, huffMask)
		_ = t2
		_ = herr
		if herr != nil {
			return nil, herr
		}
		t3, herr := fetchHuff(&rbr3, huffTable, huffBits, huffMask)
		_ = t3
		_ = herr
		if herr != nil {
			return nil, herr
		}
		if use4 {
			t4, err4 := fetchHuff(&rbr4, huffTable, huffBits, huffMask)
			_ = t4
			_ = err4
			if err4 != nil {
				return nil, err4
			}
			outbuf[out4] = byte(t4 >> 8)
			out4++
			rbr4.cnt -= uint32(t4 & 0xff)
		}
		outbuf[out1] = byte(t1 >> 8)
		out1++
		rbr1.cnt -= uint32(t1 & 0xff)
		outbuf[out2] = byte(t2 >> 8)
		out2++
		rbr2.cnt -= uint32(t2 & 0xff)
		outbuf[out3] = byte(t3 >> 8)
		out3++
		rbr3.cnt -= uint32(t3 & 0xff)
	}
	return []byte(outbuf), nil
}

func fetchHuff(rbr *reverseBitReader, huffTable []uint16, huffBits uint32, huffMask uint32) (tval uint16, rerr error) {
	if !rbr.fetch(uint8(huffBits)) {
		return 0, rbr.makeError(moxierun.Lit("literals Huffman stream out of bits"))
	}
	idx := (rbr.bits >> (rbr.cnt - huffBits)) & huffMask
	_ = idx
	return huffTable[idx], nil
}
