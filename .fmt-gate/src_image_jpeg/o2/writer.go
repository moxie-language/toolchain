package jpeg

import (
	"moxieout/bufio"
	"moxieout/errors"
	"moxieout/image"
	"moxieout/image/color"
	"moxieout/io"
	"moxieout/moxierun"
)

func div(a int32, b int32) (out int32) {
	if a >= 0 {
		return (a + (b >> 1)) / b
	}
	return -((-a + (b >> 1)) / b)
}

func _bitCount() (out []byte) {
	return []byte([]byte{0, 1, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 4, 4, 4, 4, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8})
}

type quantIndex int32

const (
	quantIndexLuminance   quantIndex = 0
	quantIndexChrominance            = quantIndex(1)
	nQuantIndex                      = quantIndex(2)
)

func _unscaledQuant() (out [][]byte) {
	return [][]byte{[]byte{16, 11, 12, 14, 12, 10, 16, 14, 13, 14, 18, 17, 16, 19, 24, 40, 26, 24, 22, 22, 24, 49, 35, 37, 29, 40, 58, 51, 61, 60, 57, 51, 56, 55, 64, 72, 92, 78, 64, 68, 87, 69, 55, 56, 80, 109, 81, 87, 95, 98, 103, 104, 103, 62, 77, 113, 121, 112, 100, 120, 92, 101, 103, 99}, []byte{17, 18, 18, 24, 21, 24, 47, 26, 26, 47, 99, 66, 56, 66, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99}}

}

type huffIndex int32

const (
	huffIndexLuminanceDC   huffIndex = 0
	huffIndexLuminanceAC             = huffIndex(1)
	huffIndexChrominanceDC           = huffIndex(2)
	huffIndexChrominanceAC           = huffIndex(3)
	nHuffIndex                       = huffIndex(4)
)

type huffmanSpec struct {
	count []byte
	value []byte
}

var _theHuffmanSpecTable = []huffmanSpec{{[]byte{0, 1, 5, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0}, []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}}, {[]byte{0, 2, 1, 3, 3, 2, 4, 3, 5, 5, 4, 4, 0, 0, 1, 125}, []byte{0x01, 0x02, 0x03, 0x00, 0x04, 0x11, 0x05, 0x12, 0x21, 0x31, 0x41, 0x06, 0x13, 0x51, 0x61, 0x07, 0x22, 0x71, 0x14, 0x32, 0x81, 0x91, 0xa1, 0x08, 0x23, 0x42, 0xb1, 0xc1, 0x15, 0x52, 0xd1, 0xf0, 0x24, 0x33, 0x62, 0x72, 0x82, 0x09, 0x0a, 0x16, 0x17, 0x18, 0x19, 0x1a, 0x25, 0x26, 0x27, 0x28, 0x29, 0x2a, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4a, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59, 0x5a, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6a, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79, 0x7a, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89, 0x8a, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9a, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6, 0xa7, 0xa8, 0xa9, 0xaa, 0xb2, 0xb3, 0xb4, 0xb5, 0xb6, 0xb7, 0xb8, 0xb9, 0xba, 0xc2, 0xc3, 0xc4, 0xc5, 0xc6, 0xc7, 0xc8, 0xc9, 0xca, 0xd2, 0xd3, 0xd4, 0xd5, 0xd6, 0xd7, 0xd8, 0xd9, 0xda, 0xe1, 0xe2, 0xe3, 0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xea, 0xf1, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8, 0xf9, 0xfa}}, {[]byte{0, 3, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0}, []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}}, {[]byte{0, 2, 1, 2, 4, 4, 3, 4, 7, 5, 4, 4, 0, 1, 2, 119}, []byte{0x00, 0x01, 0x02, 0x03, 0x11, 0x04, 0x05, 0x21, 0x31, 0x06, 0x12, 0x41, 0x51, 0x07, 0x61, 0x71, 0x13, 0x22, 0x32, 0x81, 0x08, 0x14, 0x42, 0x91, 0xa1, 0xb1, 0xc1, 0x09, 0x23, 0x33, 0x52, 0xf0, 0x15, 0x62, 0x72, 0xd1, 0x0a, 0x16, 0x24, 0x34, 0xe1, 0x25, 0xf1, 0x17, 0x18, 0x19, 0x1a, 0x26, 0x27, 0x28, 0x29, 0x2a, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4a, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59, 0x5a, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6a, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79, 0x7a, 0x82, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89, 0x8a, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9a, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6, 0xa7, 0xa8, 0xa9, 0xaa, 0xb2, 0xb3, 0xb4, 0xb5, 0xb6, 0xb7, 0xb8, 0xb9, 0xba, 0xc2, 0xc3, 0xc4, 0xc5, 0xc6, 0xc7, 0xc8, 0xc9, 0xca, 0xd2, 0xd3, 0xd4, 0xd5, 0xd6, 0xd7, 0xd8, 0xd9, 0xda, 0xe2, 0xe3, 0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xea, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8, 0xf9, 0xfa}}}

func _theHuffmanSpec() (out []huffmanSpec) { return _theHuffmanSpecTable }

func initHuffmanLUT(s huffmanSpec) (out []uint32) {
	var maxValue int32 = 0
	_ = maxValue
	for _, v := range s.value {
		_ = v
		if int32(v) > maxValue {
			maxValue = int32(v)
		}
	}
	h := make([]uint32, maxValue+1)
	_ = h
	var (
		code       = uint32(0)
		k    int32 = int32(0)
	)
	_ = code
	_ = k

	var nBits uint32
	_ = nBits
	for i := int32(0); i < int32(len(s.count)); i++ {
		nBits = uint32(i+1) << 24
		for j := uint8(0); j < s.count[i]; j++ {
			h[s.value[k]] = nBits | code
			code++
			k++
		}
		code <<= 1
	}
	return h
}

func _initHuffmanLUT() (out [][]uint32) {
	lut := make([][]uint32, int32(len(_theHuffmanSpec())))
	_ = lut
	specs := _theHuffmanSpec()
	_ = specs
	for __moxie_i, s := range specs {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		lut[i] = initHuffmanLUT(s)
	}
	return lut
}

type writer interface {
	Flush() error
	io.Writer
	io.ByteWriter
}

type encoder struct {
	w        writer
	err      error
	buf      []byte
	bits     uint32
	nBits    uint32
	quant    [][]byte
	huffLUT  [][]uint32
	bitCount []byte
}

func (e *encoder) flush() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).flush called on nil"))
	}
	if e.err != nil {
		return
	}
	e.err = e.w.Flush()
}

func (e *encoder) write(p []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).write called on nil"))
	}
	if e.err != nil {
		return
	}
	_, e.err = e.w.Write(p)
}

func (e *encoder) writeByte(b byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).writeByte called on nil"))
	}
	if e.err != nil {
		return
	}
	e.err = e.w.WriteByte(b)
}

func (e *encoder) emit(bitsVal uint32, nBits uint32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).emit called on nil"))
	}
	nBits += e.nBits
	bitsVal <<= 32 - nBits
	bitsVal |= e.bits

	var b uint8
	_ = b
	for nBits >= 8 {
		b = uint8(bitsVal >> 24)
		e.writeByte(b)
		if b == 0xff {
			e.writeByte(0x00)
		}
		bitsVal <<= 8
		nBits -= 8
	}
	e.bits, e.nBits = bitsVal, nBits
}

func (e *encoder) emitHuff(h huffIndex, value int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).emitHuff called on nil"))
	}
	x := e.huffLUT[h][value]
	_ = x
	e.emit(x&(1<<24-1), x>>24)
}

func (e *encoder) emitHuffRLE(h huffIndex, runLength int32, value int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).emitHuffRLE called on nil"))
	}
	a, b := value, value
	_ = a
	_ = b
	if a < 0 {
		a, b = -value, value-1
	}
	var nBits uint32
	_ = nBits
	if a < 0x100 {
		nBits = uint32(e.bitCount[a])
	} else {
		nBits = 8 + uint32(e.bitCount[a>>8])
	}
	e.emitHuff(h, runLength<<4|int32(nBits))
	if nBits > 0 {
		e.emit(uint32(b)&(1<<nBits-1), nBits)
	}
}

func (e *encoder) writeMarkerHeader(marker uint8, markerlen int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).writeMarkerHeader called on nil"))
	}
	e.buf[0] = 0xff
	e.buf[1] = marker
	e.buf[2] = uint8(markerlen >> 8)
	e.buf[3] = uint8(markerlen & 0xff)
	e.write(moxierun.Reslice(e.buf, int32(0), int32(4)))
}

func (e *encoder) writeDQT() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).writeDQT called on nil"))
	}
	var markerlen = 2 + int32(nQuantIndex)*(1+blockSize)
	_ = markerlen
	e.writeMarkerHeader(dqtMarker, markerlen)
	for __moxie_i := range e.quant {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		e.writeByte(uint8(i))
		e.write(e.quant[i])
	}
}

func (e *encoder) writeSOF0(size image.Point, nComponent int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).writeSOF0 called on nil"))
	}
	markerlen := 8 + 3*nComponent
	_ = markerlen
	e.writeMarkerHeader(sof0Marker, markerlen)
	e.buf[0] = 8
	e.buf[1] = uint8(size.Y >> 8)
	e.buf[2] = uint8(size.Y & 0xff)
	e.buf[3] = uint8(size.X >> 8)
	e.buf[4] = uint8(size.X & 0xff)
	e.buf[5] = uint8(nComponent)
	if nComponent == 1 {
		e.buf[6] = 1

		e.buf[7] = 0x11
		e.buf[8] = 0x00
	} else {
		for i := int32(0); i < nComponent; i++ {
			e.buf[3*i+6] = uint8(i + 1)

			e.buf[3*i+7] = moxierun.Lit("\x22\x11\x11")[i]
			e.buf[3*i+8] = moxierun.Lit("\x00\x01\x01")[i]
		}
	}
	e.write(moxierun.Reslice(e.buf, int32(0), int32(3*(nComponent-1)+9)))
}

func (e *encoder) writeDHT(nComponent int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).writeDHT called on nil"))
	}
	var markerlen int32 = 2
	_ = markerlen
	allSpecs := _theHuffmanSpec()
	_ = allSpecs
	specs := allSpecs
	_ = specs
	if nComponent == 1 {

		specs = moxierun.Resize(specs, 2)
	}
	for _, s := range specs {
		_ = s
		markerlen += 1 + 16 + int32(len(s.value))
	}
	e.writeMarkerHeader(dhtMarker, markerlen)
	for __moxie_i, s := range specs {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		e.writeByte(moxierun.Lit("\x00\x10\x01\x11")[i])
		e.write(s.count)
		e.write(s.value)
	}
}

func (e *encoder) writeBlock(b block, q quantIndex, prevDC int32) (out int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).writeBlock called on nil"))
	}
	unzig := _unzig()
	_ = unzig
	fdct(b)

	dc := div(b[0], 8*int32(e.quant[q][0]))
	_ = dc
	e.emitHuffRLE(huffIndex(2*q+0), 0, dc-prevDC)

	h, runLength := huffIndex(2*q+1), int32(0)
	_ = h
	_ = runLength
	for zig := int32(1); zig < blockSize; zig++ {
		ac := div(b[unzig[zig]], 8*int32(e.quant[q][zig]))
		_ = ac
		if ac == 0 {
			runLength++
		} else {
			for runLength > 15 {
				e.emitHuff(h, 0xf0)
				runLength -= 16
			}
			e.emitHuffRLE(h, runLength, ac)
			runLength = 0
		}
	}
	if runLength > 0 {
		e.emitHuff(h, 0x00)
	}
	return dc
}

func toYCbCr(m image.Image, p image.Point, yBlock block, cbBlock block, crBlock block) {
	b := m.Bounds()
	_ = b
	xmax := b.Max.X - 1
	_ = xmax
	ymax := b.Max.Y - 1
	_ = ymax
	for j := int32(0); j < 8; j++ {
		for i := int32(0); i < 8; i++ {
			r, g, bb, _ := m.At(min(p.X+i, xmax), min(p.Y+j, ymax)).RGBA()
			_ = r
			_ = g
			_ = bb
			yy, cb, cr := color.RGBToYCbCr(uint8(r>>8), uint8(g>>8), uint8(bb>>8))
			_ = yy
			_ = cb
			_ = cr
			yBlock[8*j+i] = int32(yy)
			cbBlock[8*j+i] = int32(cb)
			crBlock[8*j+i] = int32(cr)
		}
	}
}

func grayToY(m *image.Gray, p image.Point, yBlock block) {
	b := m.Bounds()
	_ = b
	xmax := b.Max.X - 1
	_ = xmax
	ymax := b.Max.Y - 1
	_ = ymax
	pix := m.Pix
	_ = pix
	for j := int32(0); j < 8; j++ {
		for i := int32(0); i < 8; i++ {
			idx := m.PixOffset(min(p.X+i, xmax), min(p.Y+j, ymax))
			_ = idx
			yBlock[8*j+i] = int32(pix[idx])
		}
	}
}

func rgbaToYCbCr(m *image.RGBA, p image.Point, yBlock block, cbBlock block, crBlock block) {
	b := m.Bounds()
	_ = b
	xmax := b.Max.X - 1
	_ = xmax
	ymax := b.Max.Y - 1
	_ = ymax
	for j := int32(0); j < 8; j++ {
		sj := p.Y + j
		_ = sj
		if sj > ymax {
			sj = ymax
		}
		offset := (sj-b.Min.Y)*m.Stride - b.Min.X*4
		_ = offset
		for i := int32(0); i < 8; i++ {
			sx := p.X + i
			_ = sx
			if sx > xmax {
				sx = xmax
			}

			n := offset + sx*4
			_ = n
			yy, cb, cr := color.RGBToYCbCr(m.Pix[n], m.Pix[n+1], m.Pix[n+2])
			_ = yy
			_ = cb
			_ = cr
			yBlock[8*j+i] = int32(yy)
			cbBlock[8*j+i] = int32(cb)
			crBlock[8*j+i] = int32(cr)
		}
	}
}

func yCbCrToYCbCr(m *image.YCbCr, p image.Point, yBlock block, cbBlock block, crBlock block) {
	b := m.Bounds()
	_ = b
	xmax := b.Max.X - 1
	_ = xmax
	ymax := b.Max.Y - 1
	_ = ymax
	for j := int32(0); j < 8; j++ {
		sy := p.Y + j
		_ = sy
		if sy > ymax {
			sy = ymax
		}
		for i := int32(0); i < 8; i++ {
			sx := p.X + i
			_ = sx
			if sx > xmax {
				sx = xmax
			}
			yi := m.YOffset(sx, sy)
			_ = yi
			ci := m.COffset(sx, sy)
			_ = ci
			yBlock[8*j+i] = int32(m.Y[yi])
			cbBlock[8*j+i] = int32(m.Cb[ci])
			crBlock[8*j+i] = int32(m.Cr[ci])
		}
	}
}

func scale(dst block, src []block) {
	for i := int32(0); i < 4; i++ {
		var dstOff int32 = (i&2)<<4 | (i&1)<<2
		_ = dstOff
		for y := int32(0); y < 4; y++ {
			for x := int32(0); x < 4; x++ {
				var j int32 = 16*y + 2*x
				_ = j
				sum := src[i][j] + src[i][j+1] + src[i][j+8] + src[i][j+9]
				_ = sum
				dst[8*y+x+dstOff] = (sum + 2) >> 2
			}
		}
	}
}

var sosHeaderY = moxierun.Lit("\xff\xda\x00\x08\x01\x01\x00\x00\x3f\x00")

var sosHeaderYCbCr = moxierun.Lit("\xff\xda\x00\x0c\x03\x01\x00\x02\x11\x03\x11\x00\x3f\x00")

func (e *encoder) writeSOS(m image.Image) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*encoder).writeSOS called on nil"))
	}
	switch m.(type) {
	case *image.Gray:
		e.write(sosHeaderY)
	default:
		e.write(sosHeaderYCbCr)
	}
	var (
		b  block
		cb []block
		cr []block

		prevDCY, prevDCCb, prevDCCr int32
	)
	_ = b
	_ = cb
	_ = cr
	_ = prevDCY
	_ = prevDCCb
	_ = prevDCCr

	b = newBlock()
	cb = []block{newBlock(), newBlock(), newBlock(), newBlock()}
	cr = []block{newBlock(), newBlock(), newBlock(), newBlock()}
	bounds := m.Bounds()
	_ = bounds

	switch mm := m.(type) {

	case *image.Gray:
		for y := bounds.Min.Y; y < bounds.Max.Y; y += 8 {
			for x := bounds.Min.X; x < bounds.Max.X; x += 8 {
				p := image.Pt(x, y)
				_ = p
				grayToY(mm, p, b)
				prevDCY = e.writeBlock(b, 0, prevDCY)
			}
		}
	default:
		var rgba *image.RGBA
		if okv, okok := mm.(*image.RGBA); okok {
			rgba = okv
		}
		var ycbcr *image.YCbCr
		if okv, okok := mm.(*image.YCbCr); okok {
			ycbcr = okv
		}
		for y := bounds.Min.Y; y < bounds.Max.Y; y += 16 {
			for x := bounds.Min.X; x < bounds.Max.X; x += 16 {
				for i := int32(0); i < 4; i++ {
					var xOff int32 = (i & 1) * 8
					_ = xOff
					var yOff int32 = (i & 2) * 4
					_ = yOff
					p := image.Pt(x+xOff, y+yOff)
					_ = p
					if rgba != nil {
						rgbaToYCbCr(rgba, p, b, cb[i], cr[i])
					} else if ycbcr != nil {
						yCbCrToYCbCr(ycbcr, p, b, cb[i], cr[i])
					} else {
						toYCbCr(mm, p, b, cb[i], cr[i])
					}
					prevDCY = e.writeBlock(b, 0, prevDCY)
				}
				scale(b, cb)
				prevDCCb = e.writeBlock(b, 1, prevDCCb)
				scale(b, cr)
				prevDCCr = e.writeBlock(b, 1, prevDCCr)
			}
		}
	}

	e.emit(0x7f, 7)
}

var DefaultQuality int32 = 75

type Options struct {
	Quality int32
}

func Encode(w io.Writer, m image.Image, o *Options) (out error) {
	b := m.Bounds()
	_ = b
	if b.Dx() >= 1<<16 || b.Dy() >= 1<<16 {
		return errors.New(moxierun.Lit("jpeg: image is too large to encode"))
	}
	var e encoder
	_ = e
	e.buf = make([]byte, 16)
	e.huffLUT = _initHuffmanLUT()
	e.bitCount = _bitCount()
	if ww, ok := w.(writer); ok {
		e.w = ww
	} else {
		e.w = bufio.NewWriter(w)
	}
	var quality int32 = DefaultQuality
	_ = quality
	if o != nil {
		quality = o.Quality
		if quality < 1 {
			quality = 1
		} else if quality > 100 {
			quality = 100
		}
	}

	var scaleFactor int32
	_ = scaleFactor
	if quality < 50 {
		scaleFactor = 5000 / quality
	} else {
		scaleFactor = 200 - quality*2
	}

	e.quant = [][]byte{make([]byte, blockSize), make([]byte, blockSize)}
	uq := _unscaledQuant()
	_ = uq
	for __moxie_i := range e.quant {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		for __moxie_i := range e.quant[i] {
			_ = __moxie_i
			var j int32 = int32(__moxie_i)
			_ = j
			x := int32(uq[i][j])
			_ = x
			x = (x*scaleFactor + 50) / 100
			if x < 1 {
				x = 1
			} else if x > 255 {
				x = 255
			}
			e.quant[i][j] = uint8(x)
		}
	}
	var nComponent int32 = 3
	_ = nComponent
	switch m.(type) {

	case *image.Gray:
		nComponent = 1
	}

	e.buf[0] = 0xff
	e.buf[1] = 0xd8
	e.write(moxierun.Reslice(e.buf, int32(0), int32(2)))

	e.writeDQT()

	e.writeSOF0(b.Size(), nComponent)

	e.writeDHT(nComponent)

	e.writeSOS(m)

	e.buf[0] = 0xff
	e.buf[1] = 0xd9
	e.write(moxierun.Reslice(e.buf, int32(0), int32(2)))
	e.flush()
	return e.err
}

//mxtogo:generated stringer
func (v huffmanSpec) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v encoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Options) String() string {
	return string(moxierun.Render(v))
}
