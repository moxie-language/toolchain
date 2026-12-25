package png

import (
	"moxieout/bufio"
	"moxieout/compress/zlib"
	"moxieout/encoding/binary"
	"moxieout/hash/crc32"
	"moxieout/image"
	"moxieout/image/color"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/strconv"
)

type Encoder struct {
	CompressionLevel CompressionLevel
	BufferPool       EncoderBufferPool
}

type EncoderBufferPool interface {
	Get() *EncoderBuffer
	Put(*EncoderBuffer)
}

type EncoderBuffer encoder

type encoder struct {
	enc     *Encoder
	w       io.Writer
	m       image.Image
	cb      int32
	err     error
	header  []byte
	footer  []byte
	tmp     []byte
	cr      [][]byte
	pr      []uint8
	zw      *zlib.Writer
	zwLevel int32
	bw      *bufio.Writer
	cc      *crc32.CRC32
}

type CompressionLevel int32

var DefaultCompression CompressionLevel = 0

var NoCompression CompressionLevel = -1

var BestSpeed CompressionLevel = -2

var BestCompression CompressionLevel = -3

type opaquer interface {
	Opaque() bool
}

func opaque(m image.Image) (out bool) {
	if o, ok := m.(opaquer); ok {
		return o.Opaque()
	}
	b := m.Bounds()
	_ = b
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := m.At(x, y).RGBA()
			_ = a
			if a != 0xffff {
				return false
			}
		}
	}
	return true
}

func abs8(d uint8) (out int32) {
	if d < 128 {
		return int32(d)
	}
	return 256 - int32(d)
}

func (e *encoder) writeChunk(b []byte, name []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*encoder).writeChunk called on nil"))
	}
	if e.err != nil {
		return
	}
	n := uint32(int32(len(b)))
	_ = n
	if int32(n) != int32(len(b)) {
		e.err = newUnsupportedError(moxierun.Push(moxierun.Push(moxierun.Push([]byte(nil), name...), moxierun.Lit(" chunk is too large: ")...), strconv.Itoa(int32(len(b)))...))
		return
	}
	func() {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(e.header, 0, n)
	}()
	e.header[4] = name[0]
	e.header[5] = name[1]
	e.header[6] = name[2]
	e.header[7] = name[3]
	crc := e.cc.NewIEEE()
	_ = crc
	crc.Write(moxierun.Reslice(e.header, int32(4), int32(8)))
	crc.Write(b)
	func() {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(e.footer, 0, crc.Sum32())
	}()
	_, e.err = e.w.Write(moxierun.Reslice(e.header, int32(0), int32(8)))
	if e.err != nil {
		return
	}
	_, e.err = e.w.Write(b)
	if e.err != nil {
		return
	}
	_, e.err = e.w.Write(moxierun.Reslice(e.footer, int32(0), int32(4)))
}

func (e *encoder) writeIHDR() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*encoder).writeIHDR called on nil"))
	}
	b := e.m.Bounds()
	_ = b
	func() {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(e.tmp, 0, uint32(b.Dx()))
	}()
	func() {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(e.tmp, 4, uint32(b.Dy()))
	}()

	switch e.cb {
	case cbG8:
		e.tmp[8] = 8
		e.tmp[9] = ctGrayscale
	case cbTC8:
		e.tmp[8] = 8
		e.tmp[9] = ctTrueColor
	case cbP8:
		e.tmp[8] = 8
		e.tmp[9] = ctPaletted
	case cbP4:
		e.tmp[8] = 4
		e.tmp[9] = ctPaletted
	case cbP2:
		e.tmp[8] = 2
		e.tmp[9] = ctPaletted
	case cbP1:
		e.tmp[8] = 1
		e.tmp[9] = ctPaletted
	case cbTCA8:
		e.tmp[8] = 8
		e.tmp[9] = ctTrueColorAlpha
	case cbG16:
		e.tmp[8] = 16
		e.tmp[9] = ctGrayscale
	case cbTC16:
		e.tmp[8] = 16
		e.tmp[9] = ctTrueColor
	case cbTCA16:
		e.tmp[8] = 16
		e.tmp[9] = ctTrueColorAlpha
	}
	e.tmp[10] = 0
	e.tmp[11] = 0
	e.tmp[12] = 0
	e.writeChunk(moxierun.Reslice(e.tmp, int32(0), int32(13)), moxierun.Lit("IHDR"))
}

func (e *encoder) writePLTEAndTRNS(p []color.Color) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*encoder).writePLTEAndTRNS called on nil"))
	}
	if int32(len(p)) < 1 || int32(len(p)) > 256 {
		e.err = newFormatError(moxierun.Push(moxierun.Lit("bad palette length: "), strconv.Itoa(int32(len(p)))...))
		return
	}
	var last int32 = -1
	_ = last

	var c1 *color.NRGBA
	_ = c1
	for __moxie_i, c := range p {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		c1 = color.NRGBAModel().Convert(c).(*color.NRGBA)
		e.tmp[3*i+0] = c1.R
		e.tmp[3*i+1] = c1.G
		e.tmp[3*i+2] = c1.B
		if c1.A != 0xff {
			last = i
		}
		e.tmp[3*256+i] = c1.A
	}
	e.writeChunk(moxierun.Reslice(e.tmp, int32(0), int32(3*int32(len(p)))), moxierun.Lit("PLTE"))
	if last != -1 {
		e.writeChunk(moxierun.Reslice(e.tmp, int32(3*256), int32(3*256+1+last)), moxierun.Lit("tRNS"))
	}
}

func (e *encoder) Write(b []byte) (out int32, derr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*encoder).Write called on nil"))
	}
	e.writeChunk(b, moxierun.Lit("IDAT"))
	if e.err != nil {
		return 0, e.err
	}
	return int32(len(b)), nil
}

func filter(cr [][]byte, pr []byte, bpp int32) (out int32) {

	n := int32(int32(len(cr[0]))) - 1
	_ = n
	var sum int32 = 0
	_ = sum
	for i := int32(0); i < n; i++ {
		cr[2][1+i] = cr[0][1+i] - pr[1+i]
		sum += abs8(cr[2][1+i])
	}
	var best int32 = sum
	_ = best
	bestFilter := ftUp
	_ = bestFilter

	sum = 0
	for i := int32(0); i < bpp; i++ {
		cr[4][1+i] = cr[0][1+i] - pr[1+i]
		sum += abs8(cr[4][1+i])
	}
	for i := bpp; i < n; i++ {
		cr[4][1+i] = cr[0][1+i] - paeth(cr[0][1+i-bpp], pr[1+i], pr[1+i-bpp])
		sum += abs8(cr[4][1+i])
		if sum >= best {
			break
		}
	}
	if sum < best {
		best = sum
		bestFilter = ftPaeth
	}

	sum = 0
	for i := int32(0); i < n; i++ {
		sum += abs8(cr[0][1+i])
		if sum >= best {
			break
		}
	}
	if sum < best {
		best = sum
		bestFilter = ftNone
	}

	sum = 0
	for i := int32(0); i < bpp; i++ {
		cr[1][1+i] = cr[0][1+i]
		sum += abs8(cr[1][1+i])
	}
	for i := bpp; i < n; i++ {
		cr[1][1+i] = cr[0][1+i] - cr[0][1+i-bpp]
		sum += abs8(cr[1][1+i])
		if sum >= best {
			break
		}
	}
	if sum < best {
		best = sum
		bestFilter = ftSub
	}

	sum = 0
	for i := int32(0); i < bpp; i++ {
		cr[3][1+i] = cr[0][1+i] - pr[1+i]/2
		sum += abs8(cr[3][1+i])
	}
	for i := bpp; i < n; i++ {
		cr[3][1+i] = cr[0][1+i] - uint8((int32(cr[0][1+i-bpp])+int32(pr[1+i]))/2)
		sum += abs8(cr[3][1+i])
		if sum >= best {
			break
		}
	}
	if sum < best {
		bestFilter = ftAverage
	}
	return int32(bestFilter)
}

func (e *encoder) writeImage(w io.Writer, m image.Image, cb int32, level int32) (out error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*encoder).writeImage called on nil"))
	}
	if e.zw == nil || e.zwLevel != level {
		zw, err := zlib.NewWriterLevel(w, level)
		_ = zw
		_ = err
		if err != nil {
			return err
		}
		e.zw = zw
		e.zwLevel = level
	} else {
		e.zw.Reset(w)
	}
	defer e.zw.Close()
	var bitsPerPixel int32 = 0
	_ = bitsPerPixel
	switch cb {
	case cbG8:
		bitsPerPixel = 8
	case cbTC8:
		bitsPerPixel = 24
	case cbP8:
		bitsPerPixel = 8
	case cbP4:
		bitsPerPixel = 4
	case cbP2:
		bitsPerPixel = 2
	case cbP1:
		bitsPerPixel = 1
	case cbTCA8:
		bitsPerPixel = 32
	case cbTC16:
		bitsPerPixel = 48
	case cbTCA16:
		bitsPerPixel = 64
	case cbG16:
		bitsPerPixel = 16
	}

	b := m.Bounds()
	_ = b
	var sz int32 = 1 + (bitsPerPixel*b.Dx()+7)/8
	_ = sz
	for __moxie_i := range e.cr {
		_ = __moxie_i
		var k int32 = int32(__moxie_i)
		_ = k
		if int32(cap(e.cr[k])) < sz {
			e.cr[k] = make([]uint8, sz)
		} else {
			e.cr[k] = moxierun.Resize(e.cr[k], sz)
		}
		e.cr[k][0] = uint8(k)
	}
	cr := e.cr
	_ = cr
	if int32(cap(e.pr)) < sz {
		e.pr = make([]uint8, sz)
	} else {
		e.pr = moxierun.Resize(e.pr, sz)
		for __moxie_i := range e.pr {
			_ = __moxie_i
			var z int32 = int32(__moxie_i)
			_ = z
			e.pr[z] = 0
		}
	}
	pr := e.pr
	_ = pr
	var gray *image.Gray
	_ = gray
	if okv, okok := m.(*image.Gray); okok {
		gray = okv
	}
	var rgba *image.RGBA
	_ = rgba
	if okv, okok := m.(*image.RGBA); okok {
		rgba = okv
	}
	var paletted *image.Paletted
	_ = paletted
	if okv, okok := m.(*image.Paletted); okok {
		paletted = okv
	}
	var nrgba *image.NRGBA
	_ = nrgba
	if okv, okok := m.(*image.NRGBA); okok {
		nrgba = okv
	}

	var i int32
	_ = i
	var offset int32
	_ = offset
	var cg *color.Gray
	_ = cg
	var cr0 []byte
	_ = cr0
	var stride int32
	_ = stride
	var pix []byte
	_ = pix
	var j0, j1 int32
	_ = j0
	_ = j1
	var rr, gg, bb uint32
	_ = rr
	_ = gg
	_ = bb
	var pi image.PalettedImage
	_ = pi
	var a8 uint8
	_ = a8
	var c36 int32
	_ = c36
	var pixelsPerByte int32
	_ = pixelsPerByte
	var src []byte
	_ = src
	var a32 uint32
	_ = a32
	var cn *color.NRGBA
	_ = cn
	var cg16 *color.Gray16
	_ = cg16
	var cn64 *color.NRGBA64
	_ = cn64
	var f int32
	_ = f
	var bpp int32
	_ = bpp
	for y := b.Min.Y; y < b.Max.Y; y++ {

		i = 1
		switch cb {
		case cbG8:
			if gray != nil {
				offset = (y - b.Min.Y) * gray.Stride
				mxutil.CopyAt(cr[0], 1, moxierun.Reslice(gray.Pix, int32(offset), int32(offset+b.Dx())))
			} else {
				for x := b.Min.X; x < b.Max.X; x++ {
					cg = color.GrayModel().Convert(m.At(x, y)).(*color.Gray)
					cr[0][i] = cg.Y
					i++
				}
			}
		case cbTC8:

			cr0 = cr[0]
			stride, pix = 0, []byte(nil)
			if rgba != nil {
				stride, pix = rgba.Stride, rgba.Pix
			} else if nrgba != nil {
				stride, pix = nrgba.Stride, nrgba.Pix
			}
			if stride != 0 {
				j0 = (y - b.Min.Y) * stride
				j1 = j0 + b.Dx()*4
				for j := j0; j < j1; j += 4 {
					cr0[i+0] = pix[j+0]
					cr0[i+1] = pix[j+1]
					cr0[i+2] = pix[j+2]
					i += 3
				}
			} else {
				for x := b.Min.X; x < b.Max.X; x++ {
					rr, gg, bb, _ = m.At(x, y).RGBA()
					cr0[i+0] = uint8(rr >> 8)
					cr0[i+1] = uint8(gg >> 8)
					cr0[i+2] = uint8(bb >> 8)
					i += 3
				}
			}
		case cbP8:
			if paletted != nil {
				offset = (y - b.Min.Y) * paletted.Stride
				mxutil.CopyAt(cr[0], 1, moxierun.Reslice(paletted.Pix, int32(offset), int32(offset+b.Dx())))
			} else {
				pi = m.(image.PalettedImage)
				for x := b.Min.X; x < b.Max.X; x++ {
					cr[0][i] = pi.ColorIndexAt(x, y)
					i += 1
				}
			}
		case cbP4, cbP2, cbP1:
			pi = m.(image.PalettedImage)
			a8 = 0
			c36 = 0
			pixelsPerByte = 8 / bitsPerPixel
			for x := b.Min.X; x < b.Max.X; x++ {
				a8 = a8<<uint32(bitsPerPixel) | pi.ColorIndexAt(x, y)
				c36++
				if c36 == pixelsPerByte {
					cr[0][i] = a8
					i += 1
					a8 = 0
					c36 = 0
				}
			}
			if c36 != 0 {
				for c36 != pixelsPerByte {
					a8 = a8 << uint32(bitsPerPixel)
					c36++
				}
				cr[0][i] = a8
			}
		case cbTCA8:
			if nrgba != nil {
				offset = (y - b.Min.Y) * nrgba.Stride
				mxutil.CopyAt(cr[0], 1, moxierun.Reslice(nrgba.Pix, int32(offset), int32(offset+b.Dx()*4)))
			} else if rgba != nil {
				src = moxierun.Reslice(rgba.Pix, int32(rgba.PixOffset(b.Min.X, y)), int32(rgba.PixOffset(b.Max.X, y)))
				for k := int32(0); int32(len(src))-k >= 4; k += 4 {
					if src[k+3] == 0x00 {
						cr[0][1+k] = 0
						cr[0][1+k+1] = 0
						cr[0][1+k+2] = 0
						cr[0][1+k+3] = 0
					} else if src[k+3] == 0xff {
						cr[0][1+k] = src[k]
						cr[0][1+k+1] = src[k+1]
						cr[0][1+k+2] = src[k+2]
						cr[0][1+k+3] = src[k+3]
					} else {

						var mul uint32 = 0x101 * 0xffff
						_ = mul
						a32 = uint32(src[k+3]) * 0x101
						cr[0][1+k] = uint8((uint32(src[k]) * mul / a32) >> 8)
						cr[0][1+k+1] = uint8((uint32(src[k+1]) * mul / a32) >> 8)
						cr[0][1+k+2] = uint8((uint32(src[k+2]) * mul / a32) >> 8)
						cr[0][1+k+3] = src[k+3]
					}
				}
			} else {

				for x := b.Min.X; x < b.Max.X; x++ {
					cn = color.NRGBAModel().Convert(m.At(x, y)).(*color.NRGBA)
					cr[0][i+0] = cn.R
					cr[0][i+1] = cn.G
					cr[0][i+2] = cn.B
					cr[0][i+3] = cn.A
					i += 4
				}
			}
		case cbG16:
			for x := b.Min.X; x < b.Max.X; x++ {
				cg16 = color.Gray16Model().Convert(m.At(x, y)).(*color.Gray16)
				cr[0][i+0] = uint8(cg16.Y >> 8)
				cr[0][i+1] = uint8(cg16.Y)
				i += 2
			}
		case cbTC16:

			for x := b.Min.X; x < b.Max.X; x++ {
				rr, gg, bb, _ = m.At(x, y).RGBA()
				cr[0][i+0] = uint8(rr >> 8)
				cr[0][i+1] = uint8(rr)
				cr[0][i+2] = uint8(gg >> 8)
				cr[0][i+3] = uint8(gg)
				cr[0][i+4] = uint8(bb >> 8)
				cr[0][i+5] = uint8(bb)
				i += 6
			}
		case cbTCA16:

			for x := b.Min.X; x < b.Max.X; x++ {
				cn64 = color.NRGBA64Model().Convert(m.At(x, y)).(*color.NRGBA64)
				cr[0][i+0] = uint8(cn64.R >> 8)
				cr[0][i+1] = uint8(cn64.R)
				cr[0][i+2] = uint8(cn64.G >> 8)
				cr[0][i+3] = uint8(cn64.G)
				cr[0][i+4] = uint8(cn64.B >> 8)
				cr[0][i+5] = uint8(cn64.B)
				cr[0][i+6] = uint8(cn64.A >> 8)
				cr[0][i+7] = uint8(cn64.A)
				i += 8
			}
		}

		f = int32(ftNone)
		if level != zlib.NoCompression && cb != cbP8 && cb != cbP4 && cb != cbP2 && cb != cbP1 {

			bpp = bitsPerPixel / 8
			f = filter(cr, pr, bpp)
		}

		if _, err := e.zw.Write(cr[f]); err != nil {
			return err
		}

		pr, cr[0] = cr[0], pr
	}
	return nil
}

func (e *encoder) writeIDATs() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*encoder).writeIDATs called on nil"))
	}
	if e.err != nil {
		return
	}
	if e.bw == nil {
		e.bw = bufio.NewWriterSize(e, 1<<15)
	} else {
		e.bw.Reset(e)
	}
	e.err = e.writeImage(e.bw, e.m, e.cb, levelToZlib(e.enc.CompressionLevel))
	if e.err != nil {
		return
	}
	e.err = e.bw.Flush()
}

func levelToZlib(l CompressionLevel) (out int32) {
	switch l {
	case DefaultCompression:
		return zlib.DefaultCompression
	case NoCompression:
		return zlib.NoCompression
	case BestSpeed:
		return zlib.BestSpeed
	case BestCompression:
		return zlib.BestCompression
	default:
		return zlib.DefaultCompression
	}
	panic("moxie: unreachable")
}

func (e *encoder) writeIEND() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*encoder).writeIEND called on nil"))
	}
	e.writeChunk(nil, moxierun.Lit("IEND"))
}

func Encode(w io.Writer, m image.Image) (out error) {
	var e Encoder
	_ = e
	return e.Encode(w, m)
}

func (enc *Encoder) Encode(w io.Writer, m image.Image) (out error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*Encoder).Encode called on nil"))
	}

	mw, mh := int64(func() int32 {
		__moxie_recv := m.Bounds()
		_ = __moxie_recv
		return __moxie_recv.Dx()
	}()), int64(func() int32 {
		__moxie_recv := m.Bounds()
		_ = __moxie_recv
		return __moxie_recv.Dy()
	}())
	_ = mw
	_ = mh
	if mw <= 0 || mh <= 0 || mw >= 1<<32 || mh >= 1<<32 {
		return newFormatError(moxierun.Push(moxierun.Push(moxierun.Push(moxierun.Lit("invalid image size: "), strconv.FormatInt(mw, 10)...), 'x'), strconv.FormatInt(mh, 10)...))
	}
	var e *encoder
	_ = e
	if enc.BufferPool != nil {
		buffer := enc.BufferPool.Get()
		_ = buffer
		e = (*encoder)(buffer)
	}
	if e == nil {
		e = &encoder{}
	}

	if moxierun.BytesEqual(e.tmp, nil) {
		e.header = make([]byte, 8)
		e.footer = make([]byte, 4)
		e.tmp = make([]byte, 4*256)
		e.cr = make([][]byte, nFilter)
	}
	if enc.BufferPool != nil {
		defer enc.BufferPool.Put((*EncoderBuffer)(e))
	}
	e.enc = enc
	e.w = w
	e.m = m
	if e.cc == nil {
		e.cc = crc32.NewCRC32()
	}
	var pal []color.Color
	_ = pal

	if _, ok := m.(image.PalettedImage); ok {
		if okv, okok := moxierun.AssertOK[image.Palette](m.ColorModel()); okok {
			pal = okv
		}
	}
	if pal != nil {
		if int32(len(pal)) <= 2 {
			e.cb = cbP1
		} else if int32(len(pal)) <= 4 {
			e.cb = cbP2
		} else if int32(len(pal)) <= 16 {
			e.cb = cbP4
		} else {
			e.cb = cbP8
		}
	} else {
		switch m.ColorModel() {
		case color.GrayModel():
			e.cb = cbG8
		case color.Gray16Model():
			e.cb = cbG16
		case color.RGBAModel(), color.NRGBAModel(), color.AlphaModel():
			if opaque(m) {
				e.cb = cbTC8
			} else {
				e.cb = cbTCA8
			}
		default:
			if opaque(m) {
				e.cb = cbTC16
			} else {
				e.cb = cbTCA16
			}
		}
	}
	_, e.err = w.Write([]byte(Magic))
	e.writeIHDR()
	if pal != nil {
		e.writePLTEAndTRNS(pal)
	}
	e.writeIDATs()
	e.writeIEND()
	return e.err
}

//mxtogo:generated stringer
func (v Encoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v encoder) String() string {
	return string(moxierun.Render(v))
}
