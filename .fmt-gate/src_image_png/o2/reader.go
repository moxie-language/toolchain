package png

import (
	"moxieout/compress/zlib"
	"moxieout/encoding/binary"
	"moxieout/fmt"
	"moxieout/hash"
	"moxieout/hash/crc32"
	"moxieout/image"
	"moxieout/image/color"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

var ctGrayscale byte = 0

var ctTrueColor byte = 2

var ctPaletted byte = 3

var ctGrayscaleAlpha byte = 4

var ctTrueColorAlpha byte = 6

const (
	cbInvalid = 0
	cbG1      = 1
	cbG2      = 2
	cbG4      = 3
	cbG8      = 4
	cbGA8     = 5
	cbTC8     = 6
	cbP1      = 7
	cbP2      = 8
	cbP4      = 9
	cbP8      = 10
	cbTCA8    = 11
	cbG16     = 12
	cbGA16    = 13
	cbTC16    = 14
	cbTCA16   = 15
)

func cbPaletted(cb int32) (out bool) { return cbP1 <= cb && cb <= cbP8 }

func cbTrueColor(cb int32) (out bool) { return cb == cbTC8 || cb == cbTC16 }

var ftNone byte = 0

var ftSub byte = 1

var ftUp byte = 2

var ftAverage byte = 3

var ftPaeth byte = 4

var nFilter int32 = 5

var itNone int32 = 0

var itAdam7 int32 = 1

type interlaceScan struct {
	xFactor int32
	yFactor int32
	xOffset int32
	yOffset int32
}

const (
	dsStart    = 0
	dsSeenIHDR = 1
	dsSeenPLTE = 2
	dsSeentRNS = 3
	dsSeenIDAT = 4
	dsSeenIEND = 5
)

var Magic = moxierun.Lit("\x89PNG\r\n\x1a\n")

type decoder struct {
	r              io.Reader
	img            image.Image
	crc            hash.Hash32
	cc             *crc32.CRC32
	width          int32
	height         int32
	depth          int32
	palette        []color.Color
	cb             int32
	stage          int32
	idatLength     uint32
	tmp            []byte
	interlace      int32
	useTransparent bool
	transparent    []byte
}

type FormatError []byte

func (e FormatError) Error() (out string) {
	return string(moxierun.Push(moxierun.Lit("png: invalid format: "), []byte((e))...))
}

func (e FormatError) String() (out string) { return string(e.Error()) }

func newFormatError(msg []byte) (out *FormatError) {
	e := FormatError(msg)
	_ = e
	return &e
}

var chunkOrderError *FormatError

type UnsupportedError []byte

func (e UnsupportedError) Error() (out string) {
	return string(moxierun.Push(moxierun.Lit("png: unsupported feature: "), []byte((e))...))
}

func (e UnsupportedError) String() (out string) { return string(e.Error()) }

func newUnsupportedError(msg []byte) (out *UnsupportedError) {
	e := UnsupportedError(msg)
	_ = e
	return &e
}

func (d *decoder) parseIHDR(length uint32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).parseIHDR called on nil"))
	}
	if length != 13 {
		return newFormatError(moxierun.Lit("bad IHDR length"))
	}
	if _, err := d.readScratch(13); err != nil {
		return err
	}
	d.crc.Write(moxierun.Reslice(d.tmp, int32(0), int32(13)))
	if d.tmp[10] != 0 {
		return newUnsupportedError(moxierun.Lit("compression method"))
	}
	if d.tmp[11] != 0 {
		return newUnsupportedError(moxierun.Lit("filter method"))
	}
	if d.tmp[12] != byte(itNone) && d.tmp[12] != byte(itAdam7) {
		return newFormatError(moxierun.Lit("invalid interlace method"))
	}
	d.interlace = int32(d.tmp[12])
	w := int32(func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(d.tmp, int32(0), int32(4)))
	}())
	_ = w
	h := int32(func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(d.tmp, int32(4), int32(8)))
	}())
	_ = h
	if w <= 0 || h <= 0 {
		return newFormatError(moxierun.Lit("non-positive dimension"))
	}
	nPixels64 := int64(w) * int64(h)
	_ = nPixels64
	nPixels := int32(nPixels64)
	_ = nPixels
	if nPixels64 != int64(nPixels) {
		return newUnsupportedError(moxierun.Lit("dimension overflow"))
	}

	if nPixels != (nPixels*8)/8 {
		return newUnsupportedError(moxierun.Lit("dimension overflow"))
	}
	d.cb = cbInvalid
	d.depth = int32(d.tmp[8])
	switch d.depth {
	case 1:
		switch d.tmp[9] {
		case ctGrayscale:
			d.cb = cbG1
		case ctPaletted:
			d.cb = cbP1
		}
	case 2:
		switch d.tmp[9] {
		case ctGrayscale:
			d.cb = cbG2
		case ctPaletted:
			d.cb = cbP2
		}
	case 4:
		switch d.tmp[9] {
		case ctGrayscale:
			d.cb = cbG4
		case ctPaletted:
			d.cb = cbP4
		}
	case 8:
		switch d.tmp[9] {
		case ctGrayscale:
			d.cb = cbG8
		case ctTrueColor:
			d.cb = cbTC8
		case ctPaletted:
			d.cb = cbP8
		case ctGrayscaleAlpha:
			d.cb = cbGA8
		case ctTrueColorAlpha:
			d.cb = cbTCA8
		}
	case 16:
		switch d.tmp[9] {
		case ctGrayscale:
			d.cb = cbG16
		case ctTrueColor:
			d.cb = cbTC16
		case ctGrayscaleAlpha:
			d.cb = cbGA16
		case ctTrueColorAlpha:
			d.cb = cbTCA16
		}
	}
	if d.cb == cbInvalid {
		return newUnsupportedError([]byte(fmt.Sprintf(moxierun.Lit("bit depth %d, color type %d"), d.tmp[8], d.tmp[9])))
	}
	d.width, d.height = int32(w), int32(h)
	return d.verifyChecksum()
}

func (d *decoder) parsePLTE(length uint32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).parsePLTE called on nil"))
	}
	np := int32(length / 3)
	_ = np
	if length%3 != 0 || np <= 0 || np > 256 || np > 1<<uint32(d.depth) {
		return newFormatError(moxierun.Lit("bad PLTE length"))
	}
	n, err := d.readScratch(3 * np)
	_ = n
	_ = err
	if err != nil {
		return err
	}
	d.crc.Write(moxierun.Reslice(d.tmp, int32(0), int32(n)))
	switch d.cb {
	case cbP1, cbP2, cbP4, cbP8:
		d.palette = make([]color.Color, 256)
		for i := int32(0); i < np; i++ {
			d.palette[i] = &color.RGBA{d.tmp[3*i+0], d.tmp[3*i+1], d.tmp[3*i+2], 0xff}
		}
		for i := np; i < 256; i++ {

			d.palette[i] = &color.RGBA{0x00, 0x00, 0x00, 0xff}
		}
		d.palette = moxierun.Resize(d.palette, np)
	case cbTC8, cbTCA8, cbTC16, cbTCA16:

	default:
		return newFormatError(moxierun.Lit("PLTE, color type mismatch"))
	}
	return d.verifyChecksum()
}

var pngScratchLen int32 = 3 * 256

var ignoredMax int32 = 4096

func (d *decoder) readScratch(n int32) (got int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).readScratch called on nil"))
	}
	d.tmp = moxierun.Resize(d.tmp, n)
	got, err = io.ReadFull(d.r, d.tmp)
	d.tmp = moxierun.Resize(d.tmp, pngScratchLen)
	return got, err
}

func (d *decoder) parsetRNS(length uint32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).parsetRNS called on nil"))
	}
	switch d.cb {
	case cbG1, cbG2, cbG4, cbG8, cbG16:
		if length != 2 {
			return newFormatError(moxierun.Lit("bad tRNS length"))
		}
		n, err := d.readScratch(int32(length))
		if err != nil {
			return err
		}
		d.crc.Write(moxierun.Reslice(d.tmp, int32(0), int32(n)))
		copy(d.transparent, moxierun.Reslice(d.tmp, int32(0), int32(length)))
		switch d.cb {
		case cbG1:
			d.transparent[1] *= 0xff
		case cbG2:
			d.transparent[1] *= 0x55
		case cbG4:
			d.transparent[1] *= 0x11
		}
		d.useTransparent = true
	case cbTC8, cbTC16:
		if length != 6 {
			return newFormatError(moxierun.Lit("bad tRNS length"))
		}
		n, err := d.readScratch(int32(length))
		if err != nil {
			return err
		}
		d.crc.Write(moxierun.Reslice(d.tmp, int32(0), int32(n)))
		copy(d.transparent, moxierun.Reslice(d.tmp, int32(0), int32(length)))
		d.useTransparent = true
	case cbP1, cbP2, cbP4, cbP8:
		if length > 256 {
			return newFormatError(moxierun.Lit("bad tRNS length"))
		}
		n, err := d.readScratch(int32(length))
		if err != nil {
			return err
		}
		d.crc.Write(moxierun.Reslice(d.tmp, int32(0), int32(n)))
		if int32(len(d.palette)) < n {
			d.palette = moxierun.Resize(d.palette, n)
		}

		var rgba *color.RGBA
		for i := int32(0); i < n; i++ {
			rgba = d.palette[i].(*color.RGBA)
			d.palette[i] = &color.NRGBA{rgba.R, rgba.G, rgba.B, d.tmp[i]}
		}
	default:
		return newFormatError(moxierun.Lit("tRNS, color type mismatch"))
	}
	return d.verifyChecksum()
}

func (d *decoder) Read(p []byte) (out int32, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).Read called on nil"))
	}
	if int32(len(p)) == 0 {
		return 0, nil
	}
	for d.idatLength == 0 {

		if verr := d.verifyChecksum(); verr != nil {
			return 0, verr
		}

		if _, rerr := d.readScratch(8); rerr != nil {
			return 0, rerr
		}
		d.idatLength = func() uint32 {
			__moxie_recv := binary.BigEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32(moxierun.Reslice(d.tmp, int32(0), int32(4)))
		}()
		if !moxierun.BytesEqual(moxierun.Reslice(d.tmp, int32(4), int32(8)), moxierun.Lit("IDAT")) {
			return 0, newFormatError(moxierun.Lit("not enough pixel data"))
		}
		d.crc.Reset()
		d.crc.Write(moxierun.Reslice(d.tmp, int32(4), int32(8)))
	}
	if int32(d.idatLength) < 0 {
		return 0, newUnsupportedError(moxierun.Lit("IDAT chunk length overflow"))
	}
	n, err := io.ReadIntoN(d.r, moxierun.Resize(p, min(int32(len(p)), int32(d.idatLength))), 0)
	_ = n
	_ = err
	d.crc.Write(moxierun.Reslice(p, int32(0), int32(n)))
	d.idatLength -= uint32(n)
	return n, err
}

func (d *decoder) decode() (out image.Image, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).decode called on nil"))
	}
	r, err := zlib.NewReader(d)
	_ = r
	_ = err
	if err != nil {
		return nil, err
	}
	defer r.Close()
	var img image.Image
	_ = img
	if d.interlace == itNone {
		img, err = d.readImagePass(r, 0, false)
		if err != nil {
			return nil, err
		}
	} else if d.interlace == itAdam7 {

		img, err = d.readImagePass(nil, 0, true)
		if err != nil {
			return nil, err
		}

		var imagePass image.Image
		_ = imagePass
		var perr error
		_ = perr
		for pass := int32(0); pass < 7; pass++ {
			imagePass, perr = d.readImagePass(r, pass, false)
			if perr != nil {
				return nil, perr
			}
			if imagePass != nil {
				d.mergePassInto(img, imagePass, pass)
			}
		}
	}
	var n int32 = 0
	_ = n
	for i := int32(0); n == 0 && err == nil; i++ {
		if i == 100 {
			return nil, io.ErrNoProgress
		}
		d.tmp = moxierun.Resize(d.tmp, 1)
		n, err = r.Read(d.tmp)
		d.tmp = moxierun.Resize(d.tmp, pngScratchLen)
	}
	if err != nil && err != io.EOF {
		return nil, newFormatError(err.Error())
	}
	if n != 0 || d.idatLength != 0 {
		return nil, newFormatError(moxierun.Lit("too much pixel data"))
	}
	return moxierun.Clone(img), nil
}

func (d *decoder) readImagePass(r io.Reader, pass int32, allocateOnly bool) (out image.Image, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).readImagePass called on nil"))
	}
	interlacing := _interlacing()
	_ = interlacing
	var bitsPerPixel int32 = 0
	_ = bitsPerPixel
	var pixOffset int32 = 0
	_ = pixOffset
	var (
		gray     *image.Gray
		rgba     *image.RGBA
		paletted *image.Paletted
		nrgba    *image.NRGBA
		gray16   *image.Gray16
		rgba64   *image.RGBA64
		nrgba64  *image.NRGBA64
		img      image.Image
	)
	_ = gray
	_ = rgba
	_ = paletted
	_ = nrgba
	_ = gray16
	_ = rgba64
	_ = nrgba64
	_ = img

	width, height := d.width, d.height
	_ = width
	_ = height
	if d.interlace == itAdam7 && !allocateOnly {
		p := interlacing[pass]
		_ = p

		width = (width - p.xOffset + p.xFactor - 1) / p.xFactor
		height = (height - p.yOffset + p.yFactor - 1) / p.yFactor

		if width == 0 || height == 0 {
			return nil, nil
		}
	}
	switch d.cb {
	case cbG1, cbG2, cbG4, cbG8:
		bitsPerPixel = d.depth
		if d.useTransparent {
			nrgba = image.NewNRGBA(image.Rect(0, 0, width, height))
			img = nrgba
		} else {
			gray = image.NewGray(image.Rect(0, 0, width, height))
			img = gray
		}
	case cbGA8:
		bitsPerPixel = 16
		nrgba = image.NewNRGBA(image.Rect(0, 0, width, height))
		img = nrgba
	case cbTC8:
		bitsPerPixel = 24
		if d.useTransparent {
			nrgba = image.NewNRGBA(image.Rect(0, 0, width, height))
			img = nrgba
		} else {
			rgba = image.NewRGBA(image.Rect(0, 0, width, height))
			img = rgba
		}
	case cbP1, cbP2, cbP4, cbP8:
		bitsPerPixel = d.depth
		paletted = image.NewPaletted(image.Rect(0, 0, width, height), d.palette)
		img = paletted
	case cbTCA8:
		bitsPerPixel = 32
		nrgba = image.NewNRGBA(image.Rect(0, 0, width, height))
		img = nrgba
	case cbG16:
		bitsPerPixel = 16
		if d.useTransparent {
			nrgba64 = image.NewNRGBA64(image.Rect(0, 0, width, height))
			img = nrgba64
		} else {
			gray16 = image.NewGray16(image.Rect(0, 0, width, height))
			img = gray16
		}
	case cbGA16:
		bitsPerPixel = 32
		nrgba64 = image.NewNRGBA64(image.Rect(0, 0, width, height))
		img = nrgba64
	case cbTC16:
		bitsPerPixel = 48
		if d.useTransparent {
			nrgba64 = image.NewNRGBA64(image.Rect(0, 0, width, height))
			img = nrgba64
		} else {
			rgba64 = image.NewRGBA64(image.Rect(0, 0, width, height))
			img = rgba64
		}
	case cbTCA16:
		bitsPerPixel = 64
		nrgba64 = image.NewNRGBA64(image.Rect(0, 0, width, height))
		img = nrgba64
	}
	if allocateOnly {
		return moxierun.Clone(img), nil
	}
	var bytesPerPixel int32 = (bitsPerPixel + 7) / 8
	_ = bytesPerPixel

	rowSize := 1 + (int64(bitsPerPixel)*int64(width)+7)/8
	_ = rowSize
	if rowSize != int64(int32(rowSize)) {
		return nil, newUnsupportedError(moxierun.Lit("dimension overflow"))
	}

	cr := make([]uint8, rowSize)
	_ = cr
	pr := make([]uint8, rowSize)
	_ = pr
	for y := int32(0); y < height; y++ {

		_, err := io.ReadFull(r, cr)
		_ = err
		if err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return nil, newFormatError(moxierun.Lit("not enough pixel data"))
			}
			return nil, err
		}

		switch cr[0] {
		case ftNone:

		case ftSub:
			for i := int32(bytesPerPixel); i < (int32(len(cr)) - 1); i++ {
				cr[1+i] += cr[1+i-bytesPerPixel]
			}
		case ftUp:
			for i := int32(0); i < int32(len(cr))-1; i++ {
				cr[1+i] += pr[1+i]
			}
		case ftAverage:

			for i := int32(0); i < bytesPerPixel; i++ {
				cr[1+i] += pr[1+i] / 2
			}
			for i := int32(bytesPerPixel); i < (int32(len(cr)) - 1); i++ {
				cr[1+i] += uint8((int32(cr[1+i-bytesPerPixel]) + int32(pr[1+i])) / 2)
			}
		case ftPaeth:
			filterPaeth(cr, pr, 1, bytesPerPixel)
		default:
			return nil, newFormatError(moxierun.Lit("bad filter type"))
		}

		switch d.cb {
		case cbG1:
			if d.useTransparent {
				ty := d.transparent[1]
				_ = ty
				for x := int32(0); x < width; x += 8 {
					b := cr[1+x/8]
					_ = b
					for x2 := int32(0); x2 < 8 && x+x2 < width; x2++ {
						ycol := (b >> 7) * 0xff
						_ = ycol
						acol := uint8(0xff)
						_ = acol
						if ycol == ty {
							acol = 0x00
						}
						nrgba.SetNRGBA(x+x2, y, color.NRGBA{ycol, ycol, ycol, acol})
						b <<= 1
					}
				}
			} else {
				for x := int32(0); x < width; x += 8 {
					b := cr[1+x/8]
					_ = b
					for x2 := int32(0); x2 < 8 && x+x2 < width; x2++ {
						gray.SetGray(x+x2, y, color.Gray{(b >> 7) * 0xff})
						b <<= 1
					}
				}
			}
		case cbG2:
			if d.useTransparent {
				ty := d.transparent[1]
				_ = ty
				for x := int32(0); x < width; x += 4 {
					b := cr[1+x/4]
					_ = b
					for x2 := int32(0); x2 < 4 && x+x2 < width; x2++ {
						ycol := (b >> 6) * 0x55
						_ = ycol
						acol := uint8(0xff)
						_ = acol
						if ycol == ty {
							acol = 0x00
						}
						nrgba.SetNRGBA(x+x2, y, color.NRGBA{ycol, ycol, ycol, acol})
						b <<= 2
					}
				}
			} else {
				for x := int32(0); x < width; x += 4 {
					b := cr[1+x/4]
					_ = b
					for x2 := int32(0); x2 < 4 && x+x2 < width; x2++ {
						gray.SetGray(x+x2, y, color.Gray{(b >> 6) * 0x55})
						b <<= 2
					}
				}
			}
		case cbG4:
			if d.useTransparent {
				ty := d.transparent[1]
				_ = ty
				for x := int32(0); x < width; x += 2 {
					b := cr[1+x/2]
					_ = b
					for x2 := int32(0); x2 < 2 && x+x2 < width; x2++ {
						ycol := (b >> 4) * 0x11
						_ = ycol
						acol := uint8(0xff)
						_ = acol
						if ycol == ty {
							acol = 0x00
						}
						nrgba.SetNRGBA(x+x2, y, color.NRGBA{ycol, ycol, ycol, acol})
						b <<= 4
					}
				}
			} else {
				for x := int32(0); x < width; x += 2 {
					b := cr[1+x/2]
					_ = b
					for x2 := int32(0); x2 < 2 && x+x2 < width; x2++ {
						gray.SetGray(x+x2, y, color.Gray{(b >> 4) * 0x11})
						b <<= 4
					}
				}
			}
		case cbG8:
			if d.useTransparent {
				ty := d.transparent[1]
				_ = ty
				for x := int32(0); x < width; x++ {
					ycol := cr[1+x]
					_ = ycol
					acol := uint8(0xff)
					_ = acol
					if ycol == ty {
						acol = 0x00
					}
					nrgba.SetNRGBA(x, y, color.NRGBA{ycol, ycol, ycol, acol})
				}
			} else {
				mxutil.CopyRange(gray.Pix, pixOffset, cr, 1, int32(len(cr))-1)
				pixOffset += gray.Stride
			}
		case cbGA8:
			for x := int32(0); x < width; x++ {
				ycol := cr[1+2*x+0]
				_ = ycol
				nrgba.SetNRGBA(x, y, color.NRGBA{ycol, ycol, ycol, cr[1+2*x+1]})
			}
		case cbTC8:
			if d.useTransparent {
				var (
					pix       = nrgba.Pix
					i   int32 = int32(pixOffset)
					j   int32 = int32(0)
				)
				_ = pix
				_ = i
				_ = j
				tr, tg, tb := d.transparent[1], d.transparent[3], d.transparent[5]
				_ = tr
				_ = tg
				_ = tb
				for x := int32(0); x < width; x++ {
					rr := cr[1+j+0]
					_ = rr
					g := cr[1+j+1]
					_ = g
					b := cr[1+j+2]
					_ = b
					a := uint8(0xff)
					_ = a
					if rr == tr && g == tg && b == tb {
						a = 0x00
					}
					pix[i+0] = rr
					pix[i+1] = g
					pix[i+2] = b
					pix[i+3] = a
					i += 4
					j += 3
				}
				pixOffset += nrgba.Stride
			} else {
				var (
					pix       = rgba.Pix
					i   int32 = int32(pixOffset)
					j   int32 = int32(0)
				)
				_ = pix
				_ = i
				_ = j
				for x := int32(0); x < width; x++ {
					pix[i+0] = cr[1+j+0]
					pix[i+1] = cr[1+j+1]
					pix[i+2] = cr[1+j+2]
					pix[i+3] = 0xff
					i += 4
					j += 3
				}
				pixOffset += rgba.Stride
			}
		case cbP1:
			for x := int32(0); x < width; x += 8 {
				b := cr[1+x/8]
				_ = b
				for x2 := int32(0); x2 < 8 && x+x2 < width; x2++ {
					idx := b >> 7
					_ = idx
					if int32(len(paletted.Palette)) <= int32(idx) {
						paletted.Palette = moxierun.Resize(paletted.Palette, int32(idx)+1)
					}
					paletted.SetColorIndex(x+x2, y, idx)
					b <<= 1
				}
			}
		case cbP2:
			for x := int32(0); x < width; x += 4 {
				b := cr[1+x/4]
				_ = b
				for x2 := int32(0); x2 < 4 && x+x2 < width; x2++ {
					idx := b >> 6
					_ = idx
					if int32(len(paletted.Palette)) <= int32(idx) {
						paletted.Palette = moxierun.Resize(paletted.Palette, int32(idx)+1)
					}
					paletted.SetColorIndex(x+x2, y, idx)
					b <<= 2
				}
			}
		case cbP4:
			for x := int32(0); x < width; x += 2 {
				b := cr[1+x/2]
				_ = b
				for x2 := int32(0); x2 < 2 && x+x2 < width; x2++ {
					idx := b >> 4
					_ = idx
					if int32(len(paletted.Palette)) <= int32(idx) {
						paletted.Palette = moxierun.Resize(paletted.Palette, int32(idx)+1)
					}
					paletted.SetColorIndex(x+x2, y, idx)
					b <<= 4
				}
			}
		case cbP8:
			if int32(len(paletted.Palette)) != 256 {
				for x := int32(0); x < width; x++ {
					if int32(len(paletted.Palette)) <= int32(cr[1+x]) {
						paletted.Palette = moxierun.Resize(paletted.Palette, int32(cr[1+x])+1)
					}
				}
			}
			mxutil.CopyRange(paletted.Pix, pixOffset, cr, 1, int32(len(cr))-1)
			pixOffset += paletted.Stride
		case cbTCA8:
			mxutil.CopyRange(nrgba.Pix, pixOffset, cr, 1, int32(len(cr))-1)
			pixOffset += nrgba.Stride
		case cbG16:
			if d.useTransparent {
				ty := uint16(d.transparent[0])<<8 | uint16(d.transparent[1])
				_ = ty
				for x := int32(0); x < width; x++ {
					ycol := uint16(cr[1+2*x+0])<<8 | uint16(cr[1+2*x+1])
					_ = ycol
					acol := uint16(0xffff)
					_ = acol
					if ycol == ty {
						acol = 0x0000
					}
					nrgba64.SetNRGBA64(x, y, color.NRGBA64{ycol, ycol, ycol, acol})
				}
			} else {
				for x := int32(0); x < width; x++ {
					ycol := uint16(cr[1+2*x+0])<<8 | uint16(cr[1+2*x+1])
					_ = ycol
					gray16.SetGray16(x, y, color.Gray16{ycol})
				}
			}
		case cbGA16:
			for x := int32(0); x < width; x++ {
				ycol := uint16(cr[1+4*x+0])<<8 | uint16(cr[1+4*x+1])
				_ = ycol
				acol := uint16(cr[1+4*x+2])<<8 | uint16(cr[1+4*x+3])
				_ = acol
				nrgba64.SetNRGBA64(x, y, color.NRGBA64{ycol, ycol, ycol, acol})
			}
		case cbTC16:
			if d.useTransparent {
				tr := uint16(d.transparent[0])<<8 | uint16(d.transparent[1])
				_ = tr
				tg := uint16(d.transparent[2])<<8 | uint16(d.transparent[3])
				_ = tg
				tb := uint16(d.transparent[4])<<8 | uint16(d.transparent[5])
				_ = tb
				for x := int32(0); x < width; x++ {
					rcol := uint16(cr[1+6*x+0])<<8 | uint16(cr[1+6*x+1])
					_ = rcol
					gcol := uint16(cr[1+6*x+2])<<8 | uint16(cr[1+6*x+3])
					_ = gcol
					bcol := uint16(cr[1+6*x+4])<<8 | uint16(cr[1+6*x+5])
					_ = bcol
					acol := uint16(0xffff)
					_ = acol
					if rcol == tr && gcol == tg && bcol == tb {
						acol = 0x0000
					}
					nrgba64.SetNRGBA64(x, y, color.NRGBA64{rcol, gcol, bcol, acol})
				}
			} else {
				for x := int32(0); x < width; x++ {
					rcol := uint16(cr[1+6*x+0])<<8 | uint16(cr[1+6*x+1])
					_ = rcol
					gcol := uint16(cr[1+6*x+2])<<8 | uint16(cr[1+6*x+3])
					_ = gcol
					bcol := uint16(cr[1+6*x+4])<<8 | uint16(cr[1+6*x+5])
					_ = bcol
					rgba64.SetRGBA64(x, y, color.RGBA64{rcol, gcol, bcol, 0xffff})
				}
			}
		case cbTCA16:
			for x := int32(0); x < width; x++ {
				rcol := uint16(cr[1+8*x+0])<<8 | uint16(cr[1+8*x+1])
				_ = rcol
				gcol := uint16(cr[1+8*x+2])<<8 | uint16(cr[1+8*x+3])
				_ = gcol
				bcol := uint16(cr[1+8*x+4])<<8 | uint16(cr[1+8*x+5])
				_ = bcol
				acol := uint16(cr[1+8*x+6])<<8 | uint16(cr[1+8*x+7])
				_ = acol
				nrgba64.SetNRGBA64(x, y, color.NRGBA64{rcol, gcol, bcol, acol})
			}
		}

		pr, cr = cr, pr
	}
	return moxierun.Clone(img), nil
}

func (d *decoder) mergePassInto(dst image.Image, src image.Image, pass int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).mergePassInto called on nil"))
	}
	interlacing := _interlacing()
	_ = interlacing
	p := interlacing[pass]
	_ = p
	var (
		srcPix        []uint8
		dstPix        []uint8
		stride        int32
		rect          image.Rectangle
		bytesPerPixel int32
	)
	_ = srcPix
	_ = dstPix
	_ = stride
	_ = rect
	_ = bytesPerPixel

	switch target := dst.(type) {
	case *image.Alpha:
		srcPix = src.(*image.Alpha).Pix
		dstPix, stride, rect = target.Pix, target.Stride, target.Rect
		bytesPerPixel = 1
	case *image.Alpha16:
		srcPix = src.(*image.Alpha16).Pix
		dstPix, stride, rect = target.Pix, target.Stride, target.Rect
		bytesPerPixel = 2
	case *image.Gray:
		srcPix = src.(*image.Gray).Pix
		dstPix, stride, rect = target.Pix, target.Stride, target.Rect
		bytesPerPixel = 1
	case *image.Gray16:
		srcPix = src.(*image.Gray16).Pix
		dstPix, stride, rect = target.Pix, target.Stride, target.Rect
		bytesPerPixel = 2
	case *image.NRGBA:
		srcPix = src.(*image.NRGBA).Pix
		dstPix, stride, rect = target.Pix, target.Stride, target.Rect
		bytesPerPixel = 4
	case *image.NRGBA64:
		srcPix = src.(*image.NRGBA64).Pix
		dstPix, stride, rect = target.Pix, target.Stride, target.Rect
		bytesPerPixel = 8
	case *image.Paletted:
		source := src.(*image.Paletted)
		srcPix = source.Pix
		dstPix, stride, rect = target.Pix, target.Stride, target.Rect
		bytesPerPixel = 1
		if int32(len(target.Palette)) < int32(len(source.Palette)) {

			target.Palette = source.Palette
		}
	case *image.RGBA:
		srcPix = src.(*image.RGBA).Pix
		dstPix, stride, rect = target.Pix, target.Stride, target.Rect
		bytesPerPixel = 4
	case *image.RGBA64:
		srcPix = src.(*image.RGBA64).Pix
		dstPix, stride, rect = target.Pix, target.Stride, target.Rect
		bytesPerPixel = 8
	}
	var (
		s      int32 = int32(0)
		bounds       = src.Bounds()
	)
	_ = s
	_ = bounds
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		dBase := (y*p.yFactor+p.yOffset-rect.Min.Y)*stride + (p.xOffset-rect.Min.X)*bytesPerPixel
		_ = dBase
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			di := dBase + x*p.xFactor*bytesPerPixel
			_ = di
			mxutil.CopyAt(dstPix, di, moxierun.Reslice(srcPix, int32(s), int32(s+bytesPerPixel)))
			s += bytesPerPixel
		}
	}
}

func (d *decoder) parseIDAT(length uint32) (err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).parseIDAT called on nil"))
	}
	d.idatLength = length
	d.img, err = d.decode()
	if err != nil {
		return err
	}
	return d.verifyChecksum()
}

func (d *decoder) parseIEND(length uint32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).parseIEND called on nil"))
	}
	if length != 0 {
		return newFormatError(moxierun.Lit("bad IEND length"))
	}
	return d.verifyChecksum()
}

func (d *decoder) parseChunk(configOnly bool) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).parseChunk called on nil"))
	}

	if _, err := d.readScratch(8); err != nil {
		return err
	}
	length := func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(d.tmp, int32(0), int32(4)))
	}()
	_ = length
	d.crc.Reset()
	d.crc.Write(moxierun.Reslice(d.tmp, int32(4), int32(8)))

	switch {
	case moxierun.BytesEqual(moxierun.Reslice(d.tmp, int32(4), int32(8)), moxierun.Lit("IHDR")):
		if d.stage != dsStart {
			return chunkOrderError
		}
		d.stage = dsSeenIHDR
		return d.parseIHDR(length)
	case moxierun.BytesEqual(moxierun.Reslice(d.tmp, int32(4), int32(8)), moxierun.Lit("PLTE")):
		if d.stage != dsSeenIHDR {
			return chunkOrderError
		}
		d.stage = dsSeenPLTE
		return d.parsePLTE(length)
	case moxierun.BytesEqual(moxierun.Reslice(d.tmp, int32(4), int32(8)), moxierun.Lit("tRNS")):
		if cbPaletted(d.cb) {
			if d.stage != dsSeenPLTE {
				return chunkOrderError
			}
		} else if cbTrueColor(d.cb) {
			if d.stage != dsSeenIHDR && d.stage != dsSeenPLTE {
				return chunkOrderError
			}
		} else if d.stage != dsSeenIHDR {
			return chunkOrderError
		}
		d.stage = dsSeentRNS
		return d.parsetRNS(length)
	case moxierun.BytesEqual(moxierun.Reslice(d.tmp, int32(4), int32(8)), moxierun.Lit("IDAT")):
		if d.stage < dsSeenIHDR || d.stage > dsSeenIDAT || (d.stage == dsSeenIHDR && cbPaletted(d.cb)) {
			return chunkOrderError
		} else if d.stage == dsSeenIDAT {

			break
		}
		d.stage = dsSeenIDAT
		if configOnly {
			return nil
		}
		return d.parseIDAT(length)
	case moxierun.BytesEqual(moxierun.Reslice(d.tmp, int32(4), int32(8)), moxierun.Lit("IEND")):
		if d.stage != dsSeenIDAT {
			return chunkOrderError
		}
		d.stage = dsSeenIEND
		return d.parseIEND(length)
	}
	if length > 0x7fffffff {
		return newFormatError(fmt.Sprintf(moxierun.Lit("Bad chunk length: %d"), length))
	}

	ignored := make([]byte, ignoredMax)
	_ = ignored

	var n int32
	_ = n
	var rerr error
	_ = rerr
	var want int32
	_ = want
	for length > 0 {
		want = int32(length)
		if want > ignoredMax {
			want = ignoredMax
		}
		n, rerr = io.ReadFull(d.r, moxierun.Resize(ignored, want))
		if rerr != nil {
			return rerr
		}
		d.crc.Write(moxierun.Reslice(ignored, int32(0), int32(n)))
		length -= uint32(n)
	}
	return d.verifyChecksum()
}

func (d *decoder) verifyChecksum() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).verifyChecksum called on nil"))
	}
	if _, err := d.readScratch(4); err != nil {
		return err
	}
	if func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(d.tmp, int32(0), int32(4)))
	}() != d.crc.Sum32() {
		return newFormatError(moxierun.Lit("invalid checksum"))
	}
	return nil
}

func (d *decoder) checkHeader() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: png.(*decoder).checkHeader called on nil"))
	}
	_, err := d.readScratch(int32(int32(len(Magic))))
	_ = err
	if err != nil {
		return err
	}
	if !moxierun.BytesEqual(moxierun.Reslice(d.tmp, int32(0), int32(int32(len(Magic)))), Magic) {
		return newFormatError(moxierun.Lit("not a PNG file"))
	}
	return nil
}

func Decode(r io.Reader) (img image.Image, derr error) {
	cc := crc32.NewCRC32()
	_ = cc
	d := &decoder{r: r, crc: cc.NewIEEE(), cc: cc, transparent: make([]byte, 6), tmp: make([]byte, pngScratchLen)}
	_ = d
	if err := d.checkHeader(); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	for d.stage != dsSeenIEND {
		if err := d.parseChunk(false); err != nil {
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return nil, err
		}
	}
	return moxierun.Clone(d.img), nil
}

func DecodeConfig(r io.Reader) (cfg image.Config, derr error) {
	cc := crc32.NewCRC32()
	_ = cc
	d := &decoder{r: r, crc: cc.NewIEEE(), cc: cc, transparent: make([]byte, 6), tmp: make([]byte, pngScratchLen)}
	_ = d
	if err := d.checkHeader(); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return moxierun.Clone(image.Config{}), err
	}
	for {
		if err := d.parseChunk(true); err != nil {
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return moxierun.Clone(image.Config{}), err
		}
		if cbPaletted(d.cb) {
			if d.stage >= dsSeentRNS {
				break
			}
		} else {
			if d.stage >= dsSeenIHDR {
				break
			}
		}
	}
	var cm color.Model
	_ = cm
	switch d.cb {
	case cbG1, cbG2, cbG4, cbG8:
		cm = color.GrayModel()
	case cbGA8:
		cm = color.NRGBAModel()
	case cbTC8:
		cm = color.RGBAModel()
	case cbP1, cbP2, cbP4, cbP8:
		cm = func() color.Model {
			__moxie_iface_tmp := image.Palette(d.palette)
			return &__moxie_iface_tmp
		}()
	case cbTCA8:
		cm = color.NRGBAModel()
	case cbG16:
		cm = color.Gray16Model()
	case cbGA16:
		cm = color.NRGBA64Model()
	case cbTC16:
		cm = color.RGBA64Model()
	case cbTCA16:
		cm = color.NRGBA64Model()
	}
	return moxierun.Clone(image.Config{ColorModel: cm, Width: d.width, Height: d.height}), nil
}

func init() {
	interlacingTbl = []interlaceScan{{8, 8, 0, 0}, {8, 8, 4, 0}, {4, 8, 0, 4}, {4, 4, 2, 0}, {2, 4, 0, 2}, {2, 2, 1, 0}, {1, 2, 0, 1}}
	chunkOrderError = newFormatError(moxierun.Lit("chunk out of order"))
}

var interlacingTbl []interlaceScan

func _interlacing() (r []interlaceScan) { return interlacingTbl }

//mxtogo:generated stringer
func (v interlaceScan) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v decoder) String() string {
	return string(moxierun.Render(v))
}
