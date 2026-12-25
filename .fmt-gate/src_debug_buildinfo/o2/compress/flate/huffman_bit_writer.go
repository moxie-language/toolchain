package flate

import (
	"moxieout/io"
	"moxieout/moxierun"
)

var offsetCodeCount int32 = 30

var endBlockMarker int32 = 256

var lengthCodesStart int32 = 257

var codegenCodeCount int32 = 19

var badCode = uint8(255)

var bufferFlushSize int32 = 240

var bufferSize int32 = bufferFlushSize + 8

type huffmanBitWriter struct {
	writer               io.Writer
	bits                 uint64
	nbits                uint32
	bytes                []byte
	codegenFreq          []int32
	nbytes               int32
	literalFreq          []int32
	offsetFreq           []int32
	codegen              []uint8
	literalEncoding      *huffmanEncoder
	offsetEncoding       *huffmanEncoder
	codegenEncoding      *huffmanEncoder
	fixedLiteralEncoding *huffmanEncoder
	fixedOffsetEncoding  *huffmanEncoder
	huffOffset           *huffmanEncoder
	err                  error
}

func newHuffmanBitWriter(w io.Writer) (hbw *huffmanBitWriter) {

	hoff := newHuffmanEncoder(offsetCodeCount)
	_ = hoff
	offFreq := make([]int32, offsetCodeCount)
	_ = offFreq
	offFreq[0] = 1
	hoff.generate(offFreq, 15)
	return &huffmanBitWriter{writer: w, bytes: make([]byte, bufferSize), codegenFreq: make([]int32, codegenCodeCount), literalFreq: make([]int32, maxNumLit), offsetFreq: make([]int32, offsetCodeCount), codegen: make([]uint8, maxNumLit+offsetCodeCount+1), literalEncoding: newHuffmanEncoder(maxNumLit), codegenEncoding: newHuffmanEncoder(codegenCodeCount), offsetEncoding: newHuffmanEncoder(offsetCodeCount), fixedLiteralEncoding: generateFixedLiteralEncoding(), fixedOffsetEncoding: generateFixedOffsetEncoding(), huffOffset: hoff}
}

func (w *huffmanBitWriter) reset(writer io.Writer) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).reset called on nil"))
	}
	w.writer = writer
	w.bits, w.nbits, w.nbytes, w.err = 0, 0, 0, nil
}

func (w *huffmanBitWriter) flush() {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).flush called on nil"))
	}
	if w.err != nil {
		w.nbits = 0
		return
	}
	n := w.nbytes
	_ = n
	for w.nbits != 0 {
		w.bytes[n] = byte(w.bits)
		w.bits >>= 8
		if w.nbits > 8 {

			w.nbits -= 8
		} else {
			w.nbits = 0
		}
		n++
	}
	w.bits = 0
	w.write(moxierun.Reslice(w.bytes, int32(0), int32(n)))
	w.nbytes = 0
}

func (w *huffmanBitWriter) write(b []byte) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).write called on nil"))
	}
	if w.err != nil {
		return
	}
	_, w.err = w.writer.Write(b)
}

func (w *huffmanBitWriter) writeBits(b int32, nb uint32) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).writeBits called on nil"))
	}
	if w.err != nil {
		return
	}
	w.bits |= uint64(b) << w.nbits
	w.nbits += nb
	if w.nbits >= 48 {
		pending := w.bits
		_ = pending
		w.bits >>= 48
		w.nbits -= 48
		n := w.nbytes
		_ = n

		w.bytes[n+0] = byte(pending)
		w.bytes[n+1] = byte(pending >> 8)
		w.bytes[n+2] = byte(pending >> 16)
		w.bytes[n+3] = byte(pending >> 24)
		w.bytes[n+4] = byte(pending >> 32)
		w.bytes[n+5] = byte(pending >> 40)
		n += 6
		if n >= bufferFlushSize {
			w.write(moxierun.Reslice(w.bytes, int32(0), int32(n)))
			n = 0
		}
		w.nbytes = n
	}
}

func (w *huffmanBitWriter) writeBytes(bytes []byte) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).writeBytes called on nil"))
	}
	if w.err != nil {
		return
	}
	n := w.nbytes
	_ = n
	if w.nbits&7 != 0 {
		w.err = internalError(moxierun.Lit("writeBytes with unfinished bits"))
		return
	}
	for w.nbits != 0 {
		w.bytes[n] = byte(w.bits)
		w.bits >>= 8
		w.nbits -= 8
		n++
	}
	if n != 0 {
		w.write(moxierun.Reslice(w.bytes, int32(0), int32(n)))
	}
	w.nbytes = 0
	w.write(bytes)
}

func (w *huffmanBitWriter) generateCodegen(numLiterals int32, numOffsets int32, litEnc *huffmanEncoder, offEnc *huffmanEncoder) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).generateCodegen called on nil"))
	}
	clear(w.codegenFreq)

	codegen := w.codegen
	_ = codegen

	for i := int32(0); i < numLiterals; i++ {
		codegen[i] = uint8(litEnc.codes[i].len)
	}
	for i := int32(0); i < numOffsets; i++ {
		codegen[numLiterals+i] = uint8(offEnc.codes[i].len)
	}
	codegen[numLiterals+numOffsets] = badCode
	size := codegen[0]
	_ = size
	var count int32 = 1
	_ = count
	var outIndex int32 = 0
	_ = outIndex

	var nextSize uint8
	_ = nextSize
	var n int32
	_ = n
	for inIndex := int32(1); size != badCode; inIndex++ {

		nextSize = codegen[inIndex]
		if nextSize == size {
			count++
			continue
		}

		if size != 0 {
			codegen[outIndex] = size
			outIndex++
			w.codegenFreq[size]++
			count--
			for count >= 3 {
				n = 6
				if n > count {
					n = count
				}
				codegen[outIndex] = 16
				outIndex++
				codegen[outIndex] = uint8(n - 3)
				outIndex++
				w.codegenFreq[16]++
				count -= n
			}
		} else {
			for count >= 11 {
				n = 138
				if n > count {
					n = count
				}
				codegen[outIndex] = 18
				outIndex++
				codegen[outIndex] = uint8(n - 11)
				outIndex++
				w.codegenFreq[18]++
				count -= n
			}
			if count >= 3 {

				codegen[outIndex] = 17
				outIndex++
				codegen[outIndex] = uint8(count - 3)
				outIndex++
				w.codegenFreq[17]++
				count = 0
			}
		}
		count--
		for ; count >= 0; count-- {
			codegen[outIndex] = size
			outIndex++
			w.codegenFreq[size]++
		}

		size = nextSize
		count = 1
	}

	codegen[outIndex] = uint8(badCode)
}

func (w *huffmanBitWriter) dynamicSize(litEnc *huffmanEncoder, offEnc *huffmanEncoder, extraBits int32) (size int32, numCodegens int32) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).dynamicSize called on nil"))
	}

	numCodegens = int32(len(w.codegenFreq))
	for numCodegens > 4 && w.codegenFreq[codegenOrder[numCodegens-1]] == 0 {
		numCodegens--
	}
	header := 3 + 5 + 5 + 4 + (3 * numCodegens) + w.codegenEncoding.bitLength(moxierun.Reslice(w.codegenFreq, int32(0), int32(len(w.codegenFreq)))) + int32(w.codegenFreq[16])*2 + int32(w.codegenFreq[17])*3 + int32(w.codegenFreq[18])*7
	_ = header
	size = header + litEnc.bitLength(w.literalFreq) + offEnc.bitLength(w.offsetFreq) + extraBits
	return size, numCodegens
}

func (w *huffmanBitWriter) fixedSize(extraBits int32) (size int32) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).fixedSize called on nil"))
	}
	return 3 + w.fixedLiteralEncoding.bitLength(w.literalFreq) + w.fixedOffsetEncoding.bitLength(w.offsetFreq) + extraBits
}

func (w *huffmanBitWriter) storedSize(in []byte) (size int32, ok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).storedSize called on nil"))
	}
	if moxierun.BytesEqual(in, nil) {
		return 0, false
	}
	if int32(len(in)) <= maxStoreBlockSize {
		return (int32(len(in)) + 5) * 8, true
	}
	return 0, false
}

func (w *huffmanBitWriter) writeCode(c hcode) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).writeCode called on nil"))
	}
	if w.err != nil {
		return
	}
	w.bits |= uint64(c.code) << w.nbits
	w.nbits += uint32(c.len)
	if w.nbits >= 48 {
		pending := w.bits
		_ = pending
		w.bits >>= 48
		w.nbits -= 48
		n := w.nbytes
		_ = n

		w.bytes[n+0] = byte(pending)
		w.bytes[n+1] = byte(pending >> 8)
		w.bytes[n+2] = byte(pending >> 16)
		w.bytes[n+3] = byte(pending >> 24)
		w.bytes[n+4] = byte(pending >> 32)
		w.bytes[n+5] = byte(pending >> 40)
		n += 6
		if n >= bufferFlushSize {
			w.write(moxierun.Reslice(w.bytes, int32(0), int32(n)))
			n = 0
		}
		w.nbytes = n
	}
}

func (w *huffmanBitWriter) writeDynamicHeader(numLiterals int32, numOffsets int32, numCodegens int32, isEof bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).writeDynamicHeader called on nil"))
	}
	if w.err != nil {
		return
	}

	var firstBits int32 = 4
	_ = firstBits
	if isEof {
		firstBits = 5
	}
	w.writeBits(firstBits, 3)
	w.writeBits(int32(numLiterals-257), 5)
	w.writeBits(int32(numOffsets-1), 5)
	w.writeBits(int32(numCodegens-4), 4)
	for k := int32(0); k < numCodegens; k++ {
		value := uint32(w.codegenEncoding.codes[codegenOrder[k]].len)
		_ = value
		w.writeBits(int32(value), 3)
	}
	var i int32 = 0
	_ = i
	for {
		var codeWord int32 = int32(w.codegen[i])
		_ = codeWord
		i++
		if codeWord == int32(badCode) {
			break
		}
		w.writeCode(w.codegenEncoding.codes[uint32(codeWord)])
		switch codeWord {
		case 16:
			w.writeBits(int32(w.codegen[i]), 2)
			i++
		case 17:
			w.writeBits(int32(w.codegen[i]), 3)
			i++
		case 18:
			w.writeBits(int32(w.codegen[i]), 7)
			i++
		}
	}
}

func (w *huffmanBitWriter) writeStoredHeader(length int32, isEof bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).writeStoredHeader called on nil"))
	}
	if w.err != nil {
		return
	}
	var flag int32
	_ = flag
	if isEof {
		flag = 1
	}
	w.writeBits(flag, 3)
	w.flush()
	w.writeBits(int32(length), 16)
	w.writeBits(int32(^uint16(length)), 16)
}

func (w *huffmanBitWriter) writeFixedHeader(isEof bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).writeFixedHeader called on nil"))
	}
	if w.err != nil {
		return
	}

	var value int32 = 2
	_ = value
	if isEof {
		value = 3
	}
	w.writeBits(value, 3)
}

func (w *huffmanBitWriter) writeBlock(tokens []token, eof bool, input []byte) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).writeBlock called on nil"))
	}
	if w.err != nil {
		return
	}
	tokens = moxierun.Push(tokens, token(endBlockMarker))
	numLiterals, numOffsets := w.indexTokens(tokens)
	_ = numLiterals
	_ = numOffsets

	var extraBits int32
	_ = extraBits
	storedSize, storable := w.storedSize(input)
	_ = storedSize
	_ = storable
	if storable {

		for lc := int32(lengthCodesStart + 8); lc < numLiterals; lc++ {

			extraBits += int32(w.literalFreq[lc]) * int32(lengthExtraBits[lc-lengthCodesStart])
		}
		for oc := int32(4); oc < numOffsets; oc++ {

			extraBits += int32(w.offsetFreq[oc]) * int32(offsetExtraBits[oc])
		}
	}

	var literalEncoding = w.fixedLiteralEncoding
	_ = literalEncoding
	var offsetEncoding = w.fixedOffsetEncoding
	_ = offsetEncoding
	var size = w.fixedSize(extraBits)
	_ = size

	var numCodegens int32
	_ = numCodegens

	w.generateCodegen(numLiterals, numOffsets, w.literalEncoding, w.offsetEncoding)
	w.codegenEncoding.generate(moxierun.Reslice(w.codegenFreq, int32(0), int32(len(w.codegenFreq))), 7)
	dynamicSize, numCodegens := w.dynamicSize(w.literalEncoding, w.offsetEncoding, extraBits)
	_ = dynamicSize
	_ = numCodegens
	if dynamicSize < size {
		size = dynamicSize
		literalEncoding = w.literalEncoding
		offsetEncoding = w.offsetEncoding
	}

	if storable && storedSize < size {
		w.writeStoredHeader(int32(len(input)), eof)
		w.writeBytes(input)
		return
	}

	if literalEncoding == w.fixedLiteralEncoding {
		w.writeFixedHeader(eof)
	} else {
		w.writeDynamicHeader(numLiterals, numOffsets, numCodegens, eof)
	}

	w.writeTokens(tokens, literalEncoding.codes, offsetEncoding.codes)
}

func (w *huffmanBitWriter) writeBlockDynamic(tokens []token, eof bool, input []byte) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).writeBlockDynamic called on nil"))
	}
	if w.err != nil {
		return
	}
	tokens = moxierun.Push(tokens, token(endBlockMarker))
	numLiterals, numOffsets := w.indexTokens(tokens)
	_ = numLiterals
	_ = numOffsets

	w.generateCodegen(numLiterals, numOffsets, w.literalEncoding, w.offsetEncoding)
	w.codegenEncoding.generate(moxierun.Reslice(w.codegenFreq, int32(0), int32(len(w.codegenFreq))), 7)
	size, numCodegens := w.dynamicSize(w.literalEncoding, w.offsetEncoding, 0)
	_ = size
	_ = numCodegens

	if ssize, storable := w.storedSize(input); storable && ssize < (size+size>>4) {
		w.writeStoredHeader(int32(len(input)), eof)
		w.writeBytes(input)
		return
	}

	w.writeDynamicHeader(numLiterals, numOffsets, numCodegens, eof)

	w.writeTokens(tokens, w.literalEncoding.codes, w.offsetEncoding.codes)
}

func (w *huffmanBitWriter) indexTokens(tokens []token) (numLiterals int32, numOffsets int32) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).indexTokens called on nil"))
	}
	clear(w.literalFreq)
	clear(w.offsetFreq)

	var length uint32
	_ = length
	var offset uint32
	_ = offset
	for _, t := range tokens {
		_ = t
		if t < token(matchType) {
			w.literalFreq[t.literal()]++
			continue
		}
		length = t.length()
		offset = t.offset()
		w.literalFreq[lengthCodesStart+int32(lengthCode(length))]++
		w.offsetFreq[offsetCode(offset)]++
	}

	numLiterals = int32(len(w.literalFreq))
	for w.literalFreq[numLiterals-1] == 0 {
		numLiterals--
	}

	numOffsets = int32(len(w.offsetFreq))
	for numOffsets > 0 && w.offsetFreq[numOffsets-1] == 0 {
		numOffsets--
	}
	if numOffsets == 0 {

		w.offsetFreq[0] = 1
		numOffsets = 1
	}
	w.literalEncoding.generate(w.literalFreq, 15)
	w.offsetEncoding.generate(w.offsetFreq, 15)
	return numLiterals, numOffsets
}

func (w *huffmanBitWriter) writeTokens(tokens []token, leCodes []hcode, oeCodes []hcode) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).writeTokens called on nil"))
	}
	if w.err != nil {
		return
	}

	for _, t := range tokens {
		_ = t
		if t < token(matchType) {
			w.writeCode(leCodes[t.literal()])
			continue
		}

		length := t.length()
		_ = length
		lc := lengthCode(length)
		_ = lc
		w.writeCode(leCodes[int32(lc)+lengthCodesStart])
		extraLengthBits := uint32(lengthExtraBits[lc])
		_ = extraLengthBits
		if extraLengthBits > 0 {
			extraLength := int32(length - lengthBase[lc])
			_ = extraLength
			w.writeBits(extraLength, extraLengthBits)
		}

		offset := t.offset()
		_ = offset
		oc := offsetCode(offset)
		_ = oc
		w.writeCode(oeCodes[oc])
		extraOffsetBits := uint32(offsetExtraBits[oc])
		_ = extraOffsetBits
		if extraOffsetBits > 0 {
			extraOffset := int32(offset - offsetBase[oc])
			_ = extraOffset
			w.writeBits(extraOffset, extraOffsetBits)
		}
	}
}

func (w *huffmanBitWriter) writeBlockHuff(eof bool, input []byte) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanBitWriter).writeBlockHuff called on nil"))
	}
	if w.err != nil {
		return
	}

	clear(w.literalFreq)

	histogram(input, w.literalFreq)
	w.literalFreq[endBlockMarker] = 1
	var numLiterals int32 = endBlockMarker + 1
	_ = numLiterals
	w.offsetFreq[0] = 1
	var numOffsets int32 = 1
	_ = numOffsets
	w.literalEncoding.generate(w.literalFreq, 15)

	var numCodegens int32
	_ = numCodegens

	w.generateCodegen(numLiterals, numOffsets, w.literalEncoding, w.huffOffset)
	w.codegenEncoding.generate(moxierun.Reslice(w.codegenFreq, int32(0), int32(len(w.codegenFreq))), 7)
	size, numCodegens := w.dynamicSize(w.literalEncoding, w.huffOffset, 0)
	_ = size
	_ = numCodegens

	if ssize, storable := w.storedSize(input); storable && ssize < (size+size>>4) {
		w.writeStoredHeader(int32(len(input)), eof)
		w.writeBytes(input)
		return
	}

	w.writeDynamicHeader(numLiterals, numOffsets, numCodegens, eof)
	encoding := moxierun.Reslice(w.literalEncoding.codes, int32(0), int32(257))
	_ = encoding
	n := w.nbytes
	_ = n

	var c hcode
	_ = c
	var pending uint64
	_ = pending
	for _, t := range input {
		_ = t

		c = encoding[t]
		w.bits |= uint64(c.code) << w.nbits
		w.nbits += uint32(c.len)
		if w.nbits < 48 {
			continue
		}

		pending = w.bits
		w.bits >>= 48
		w.nbits -= 48

		w.bytes[n+0] = byte(pending)
		w.bytes[n+1] = byte(pending >> 8)
		w.bytes[n+2] = byte(pending >> 16)
		w.bytes[n+3] = byte(pending >> 24)
		w.bytes[n+4] = byte(pending >> 32)
		w.bytes[n+5] = byte(pending >> 40)
		n += 6
		if n < bufferFlushSize {
			continue
		}
		w.write(moxierun.Reslice(w.bytes, int32(0), int32(n)))
		if w.err != nil {
			return
		}
		n = 0
	}
	w.nbytes = n
	w.writeCode(encoding[endBlockMarker])
}

func histogram(b []byte, h []int32) {
	h = moxierun.Resize(h, 256)
	for _, t := range b {
		_ = t
		h[t]++
	}
}

//mxtogo:generated stringer
func (v huffmanBitWriter) String() string {
	return string(moxierun.Render(v))
}
