package jpeg

import (
	"moxieout/image"
	"moxieout/image/color"
	"moxieout/image/internal/imageutil"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type FormatError []byte

func (e FormatError) Error() (out string) {
	return string(moxierun.Concat(moxierun.Lit("invalid JPEG format: "), []byte(e)))
}

func (e FormatError) String() (out string) { return string(e.Error()) }

func newFormatError(msg []byte) (out *FormatError) {
	e := FormatError(msg)
	_ = e
	return &e
}

type UnsupportedError []byte

func (e UnsupportedError) Error() (out string) {
	return string(moxierun.Concat(moxierun.Lit("unsupported JPEG feature: "), []byte(e)))
}

func (e UnsupportedError) String() (out string) { return string(e.Error()) }

func newUnsupportedError(msg []byte) (out *UnsupportedError) {
	e := UnsupportedError(msg)
	_ = e
	return &e
}

func errUnsupportedSubsamplingRatio() (out *UnsupportedError) {
	return newUnsupportedError(moxierun.Lit("luma/chroma subsampling ratio"))
}

type component struct {
	h  int32
	v  int32
	c  uint8
	tq uint8
}

var dcTable int32 = 0

var acTable int32 = 1

var maxTc byte = 1

var maxTh byte = 3

var maxTq byte = 3

var maxComponents int32 = 4

var sof0Marker = uint8(0xc0)

var sof1Marker = uint8(0xc1)

var sof2Marker = uint8(0xc2)

var dhtMarker = uint8(0xc4)

var rst0Marker = uint8(0xd0)

var rst7Marker = uint8(0xd7)

var soiMarker = uint8(0xd8)

var eoiMarker = uint8(0xd9)

var sosMarker = uint8(0xda)

var dqtMarker = uint8(0xdb)

var driMarker = uint8(0xdd)

var comMarker = uint8(0xfe)

var app0Marker = uint8(0xe0)

var app14Marker = uint8(0xee)

var app15Marker = uint8(0xef)

var adobeTransformUnknown byte = 0

var adobeTransformYCbCr byte = 1

var adobeTransformYCbCrK byte = 2

func _unzig() (out []int32) {
	return []int32{0, 1, 8, 16, 9, 2, 3, 10, 17, 24, 32, 25, 18, 11, 4, 5, 12, 19, 26, 33, 40, 48, 41, 34, 27, 20, 13, 6, 7, 14, 21, 28, 35, 42, 49, 56, 57, 50, 43, 36, 29, 22, 15, 23, 30, 37, 44, 51, 58, 59, 52, 45, 38, 31, 39, 46, 53, 60, 61, 54, 47, 55, 62, 63}
}

type channelTranslation struct {
	src    []byte
	stride int32
}

type Reader interface {
	io.ByteReader
	io.Reader
}

type bits struct {
	a uint32
	m uint32
	n int32
}

type decoder struct {
	r     io.Reader
	bits  bits
	bytes struct {
		buf         []byte
		i           int32
		j           int32
		nUnreadable int32
	}

	width               int32
	height              int32
	img1                *image.Gray
	img3                *image.YCbCr
	blackPix            []byte
	blackStride         int32
	ri                  int32
	nComp               int32
	baseline            bool
	progressive         bool
	jfif                bool
	adobeTransformValid bool
	adobeTransform      uint8
	eobRun              uint16
	comp                []component
	progCoeffs          [][]block
	huff                [][]huffman
	quant               []block
	tmp                 []byte
}

func newDecoder() (out *decoder) {
	d := &decoder{comp: make([]component, maxComponents), progCoeffs: make([][]block, maxComponents), huff: make([][]huffman, maxTc+1), quant: make([]block, maxTq+1), tmp: make([]byte, 2*blockSize)}
	_ = d
	d.bytes.buf = make([]byte, 4096)
	for tc := int32(0); tc <= int32(maxTc); tc++ {
		d.huff[tc] = make([]huffman, maxTh+1)
		for th := int32(0); th <= int32(maxTh); th++ {
			d.huff[tc][th] = *newHuffman()
		}
	}
	for tq := int32(0); tq <= int32(maxTq); tq++ {
		d.quant[tq] = newBlock()
	}
	return d
}

func (d *decoder) fill() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).fill called on nil"))
	}
	if d.bytes.i != d.bytes.j {
		moxierun.Fatal(moxierun.Lit("jpeg: fill called when unread bytes exist"))
	}

	if d.bytes.j > 2 {
		d.bytes.buf[0] = d.bytes.buf[d.bytes.j-2]
		d.bytes.buf[1] = d.bytes.buf[d.bytes.j-1]
		d.bytes.i, d.bytes.j = 2, 2
	}

	n, err := io.ReadIntoN(d.r, d.bytes.buf, d.bytes.j)
	_ = n
	_ = err
	d.bytes.j += n
	if n > 0 {
		return nil
	}
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return err
}

func (d *decoder) unreadByteStuffedByte() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).unreadByteStuffedByte called on nil"))
	}
	d.bytes.i -= d.bytes.nUnreadable
	d.bytes.nUnreadable = 0
	if d.bits.n >= 8 {
		d.bits.a >>= 8
		d.bits.n -= 8
		d.bits.m >>= 8
	}
}

func (d *decoder) readByte() (x byte, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).readByte called on nil"))
	}
	for d.bytes.i == d.bytes.j {
		if err = d.fill(); err != nil {
			return 0, err
		}
	}
	x = d.bytes.buf[d.bytes.i]
	d.bytes.i++
	d.bytes.nUnreadable = 0
	return x, nil
}

func errMissingFF00() (out *FormatError) {
	return newFormatError(moxierun.Lit("missing 0xff00 sequence"))
}

func (d *decoder) readByteStuffedByte() (x byte, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).readByteStuffedByte called on nil"))
	}

	if d.bytes.i+2 <= d.bytes.j {
		x = d.bytes.buf[d.bytes.i]
		d.bytes.i++
		d.bytes.nUnreadable = 1
		if x != 0xff {
			return x, err
		}
		if d.bytes.buf[d.bytes.i] != 0x00 {
			return 0, errMissingFF00()
		}
		d.bytes.i++
		d.bytes.nUnreadable = 2
		return 0xff, nil
	}
	d.bytes.nUnreadable = 0
	x, err = d.readByte()
	if err != nil {
		return 0, err
	}
	d.bytes.nUnreadable = 1
	if x != 0xff {
		return x, nil
	}
	x, err = d.readByte()
	if err != nil {
		return 0, err
	}
	d.bytes.nUnreadable = 2
	if x != 0x00 {
		return 0, errMissingFF00()
	}
	return 0xff, nil
}

func (d *decoder) readFullAt(p []byte, off int32, n int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).readFullAt called on nil"))
	}

	if d.bytes.nUnreadable != 0 {
		if d.bits.n >= 8 {
			d.unreadByteStuffedByte()
		}
		d.bytes.nUnreadable = 0
	}

	var m int32
	_ = m
	for n > 0 {
		m = d.bytes.j - d.bytes.i
		if m > n {
			m = n
		}
		mxutil.CopyRange(p, off, d.bytes.buf, d.bytes.i, m)
		d.bytes.i += m
		off += m
		n -= m
		if n == 0 {
			break
		}
		if err := d.fill(); err != nil {
			return err
		}
	}
	return nil
}

func (d *decoder) ignore(n int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).ignore called on nil"))
	}

	if d.bytes.nUnreadable != 0 {
		if d.bits.n >= 8 {
			d.unreadByteStuffedByte()
		}
		d.bytes.nUnreadable = 0
	}

	var m int32
	_ = m
	for {
		m = d.bytes.j - d.bytes.i
		if m > n {
			m = n
		}
		d.bytes.i += m
		n -= m
		if n == 0 {
			break
		}
		if err := d.fill(); err != nil {
			return err
		}
	}
	return nil
}

func (d *decoder) processSOF(n int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).processSOF called on nil"))
	}
	if d.nComp != 0 {
		return newFormatError(moxierun.Lit("multiple SOF markers"))
	}
	switch n {
	case 6 + 3*1:
		d.nComp = 1
	case 6 + 3*3:
		d.nComp = 3
	case 6 + 3*4:
		d.nComp = 4
	default:
		return newUnsupportedError(moxierun.Lit("number of components"))
	}
	if err := d.readFullAt(d.tmp, 0, n); err != nil {
		return err
	}

	if d.tmp[0] != 8 {
		return newUnsupportedError(moxierun.Lit("precision"))
	}
	d.height = int32(d.tmp[1])<<8 + int32(d.tmp[2])
	d.width = int32(d.tmp[3])<<8 + int32(d.tmp[4])
	if int32(d.tmp[5]) != d.nComp {
		return newFormatError(moxierun.Lit("SOF has wrong length"))
	}

	var hv byte
	_ = hv
	var h, v int32
	_ = h
	_ = v
	for i := int32(0); i < d.nComp; i++ {
		d.comp[i].c = d.tmp[6+3*i]

		for j := int32(0); j < i; j++ {
			if d.comp[i].c == d.comp[j].c {
				return newFormatError(moxierun.Lit("repeated component identifier"))
			}
		}
		d.comp[i].tq = d.tmp[8+3*i]
		if d.comp[i].tq > maxTq {
			return newFormatError(moxierun.Lit("bad Tq value"))
		}
		hv = d.tmp[7+3*i]
		h, v = int32(hv>>4), int32(hv&0x0f)
		if h < 1 || 4 < h || v < 1 || 4 < v {
			return newFormatError(moxierun.Lit("luma/chroma subsampling ratio"))
		}
		if h == 3 || v == 3 {
			return errUnsupportedSubsamplingRatio()
		}
		switch d.nComp {
		case 1:

			h, v = 1, 1
		case 3:

			switch i {
			case 0:

				if v == 4 {
					return errUnsupportedSubsamplingRatio()
				}
			case 1:
				if d.comp[0].h%h != 0 || d.comp[0].v%v != 0 {
					return errUnsupportedSubsamplingRatio()
				}
			case 2:
				if d.comp[1].h != h || d.comp[1].v != v {
					return errUnsupportedSubsamplingRatio()
				}
			}
		case 4:

			switch i {
			case 0:
				if hv != 0x11 && hv != 0x22 {
					return errUnsupportedSubsamplingRatio()
				}
			case 1, 2:
				if hv != 0x11 {
					return errUnsupportedSubsamplingRatio()
				}
			case 3:
				if d.comp[0].h != h || d.comp[0].v != v {
					return errUnsupportedSubsamplingRatio()
				}
			}
		}
		d.comp[i].h = h
		d.comp[i].v = v
	}
	return nil
}

func (d *decoder) processDQT(n int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).processDQT called on nil"))
	}

	var x byte
	_ = x
	var err error
	_ = err
	var tq byte
	_ = tq
loop:
	for n > 0 {
		n--
		x, err = d.readByte()
		if err != nil {
			return err
		}
		tq = x & 0x0f
		if tq > maxTq {
			return newFormatError(moxierun.Lit("bad Tq value"))
		}
		switch x >> 4 {
		default:
			return newFormatError(moxierun.Lit("bad Pq value"))
		case 0:
			if n < blockSize {
				break loop
			}
			n -= blockSize
			if rerr := d.readFullAt(d.tmp, 0, blockSize); rerr != nil {
				return rerr
			}
			for __moxie_i := range d.quant[tq] {
				_ = __moxie_i
				var i int32 = int32(__moxie_i)
				_ = i
				d.quant[tq][i] = int32(d.tmp[i])
			}
		case 1:
			if n < 2*blockSize {
				break loop
			}
			n -= 2 * blockSize
			if rerr := d.readFullAt(d.tmp, 0, 2*blockSize); rerr != nil {
				return rerr
			}
			for __moxie_i := range d.quant[tq] {
				_ = __moxie_i
				var i int32 = int32(__moxie_i)
				_ = i
				d.quant[tq][i] = int32(d.tmp[2*i])<<8 | int32(d.tmp[2*i+1])
			}
		}
	}
	if n != 0 {
		return newFormatError(moxierun.Lit("DQT has wrong length"))
	}
	return nil
}

func (d *decoder) processDRI(n int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).processDRI called on nil"))
	}
	if n != 2 {
		return newFormatError(moxierun.Lit("DRI has wrong length"))
	}
	if err := d.readFullAt(d.tmp, 0, 2); err != nil {
		return err
	}
	d.ri = int32(d.tmp[0])<<8 + int32(d.tmp[1])
	return nil
}

func (d *decoder) processApp0Marker(n int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).processApp0Marker called on nil"))
	}
	if n < 5 {
		return d.ignore(n)
	}
	if err := d.readFullAt(d.tmp, 0, 5); err != nil {
		return err
	}
	n -= 5
	d.jfif = d.tmp[0] == 'J' && d.tmp[1] == 'F' && d.tmp[2] == 'I' && d.tmp[3] == 'F' && d.tmp[4] == '\x00'
	if n > 0 {
		return d.ignore(n)
	}
	return nil
}

func (d *decoder) processApp14Marker(n int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).processApp14Marker called on nil"))
	}
	if n < 12 {
		return d.ignore(n)
	}
	if err := d.readFullAt(d.tmp, 0, 12); err != nil {
		return err
	}
	n -= 12
	if d.tmp[0] == 'A' && d.tmp[1] == 'd' && d.tmp[2] == 'o' && d.tmp[3] == 'b' && d.tmp[4] == 'e' {
		d.adobeTransformValid = true
		d.adobeTransform = d.tmp[11]
	}
	if n > 0 {
		return d.ignore(n)
	}
	return nil
}

func (d *decoder) decode(r io.Reader, configOnly bool) (img image.Image, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).decode called on nil"))
	}
	d.r = r

	var err error
	_ = err
	var marker byte
	_ = marker
	var n int32
	_ = n

	if err = d.readFullAt(d.tmp, 0, 2); err != nil {
		return nil, err
	}
	if d.tmp[0] != 0xff || d.tmp[1] != soiMarker {
		return nil, newFormatError(moxierun.Lit("missing SOI marker"))
	}

	for {
		err = d.readFullAt(d.tmp, 0, 2)
		if err != nil {
			return nil, err
		}
		for d.tmp[0] != 0xff {

			d.tmp[0] = d.tmp[1]
			d.tmp[1], err = d.readByte()
			if err != nil {
				return nil, err
			}
		}
		marker = d.tmp[1]
		if marker == 0 {

			continue
		}
		for marker == 0xff {

			marker, err = d.readByte()
			if err != nil {
				return nil, err
			}
		}
		if marker == eoiMarker {

			break
		}
		if rst0Marker <= marker && marker <= rst7Marker {

			continue
		}

		if err = d.readFullAt(d.tmp, 0, 2); err != nil {
			return nil, err
		}
		n = int32(d.tmp[0])<<8 + int32(d.tmp[1]) - 2
		if n < 0 {
			return nil, newFormatError(moxierun.Lit("short segment length"))
		}
		switch marker {
		case sof0Marker, sof1Marker, sof2Marker:
			d.baseline = marker == sof0Marker
			d.progressive = marker == sof2Marker
			err = d.processSOF(n)
			if configOnly && d.jfif {
				return nil, err
			}
		case dhtMarker:
			if configOnly {
				err = d.ignore(n)
			} else {
				err = d.processDHT(n)
			}
		case dqtMarker:
			if configOnly {
				err = d.ignore(n)
			} else {
				err = d.processDQT(n)
			}
		case sosMarker:
			if configOnly {
				return nil, nil
			}
			err = d.processSOS(n)
		case driMarker:
			if configOnly {
				err = d.ignore(n)
			} else {
				err = d.processDRI(n)
			}
		case app0Marker:
			err = d.processApp0Marker(n)
		case app14Marker:
			err = d.processApp14Marker(n)
		default:
			if app0Marker <= marker && marker <= app15Marker || marker == comMarker {
				err = d.ignore(n)
			} else if marker < 0xc0 {

				err = newFormatError(moxierun.Lit("unknown marker"))
			} else {
				err = newUnsupportedError(moxierun.Lit("unknown marker"))
			}
		}
		if err != nil {
			return nil, err
		}
	}
	if d.progressive {
		if err = d.reconstructProgressiveImage(); err != nil {
			return nil, err
		}
	}
	if d.img1 != nil {
		return d.img1, nil
	}
	if d.img3 != nil {
		if !moxierun.BytesEqual(d.blackPix, nil) {
			return d.applyBlack()
		} else if d.isRGB() {
			return d.convertToRGB()
		}
		return d.img3, nil
	}
	return nil, newFormatError(moxierun.Lit("missing SOS marker"))
}

func (d *decoder) applyBlack() (out image.Image, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).applyBlack called on nil"))
	}
	if !d.adobeTransformValid {
		return nil, newUnsupportedError(moxierun.Lit("unknown color model: 4-component JPEG doesn't have Adobe APP14 metadata"))
	}

	if d.adobeTransform != adobeTransformUnknown {

		rbounds := d.img3.Bounds()
		_ = rbounds
		rimg := image.NewRGBA(rbounds)
		_ = rimg
		imageutil.DrawYCbCr(rimg, rbounds, d.img3, rbounds.Min)
		for iBase, y := int32(0), rbounds.Min.Y; y < rbounds.Max.Y; iBase, y = iBase+rimg.Stride, y+1 {
			for i, x := int32(iBase+3), rbounds.Min.X; x < rbounds.Max.X; i, x = i+4, x+1 {
				rimg.Pix[i] = 255 - d.blackPix[(y-rbounds.Min.Y)*d.blackStride+(x-rbounds.Min.X)]
			}
		}
		return &image.CMYK{Pix: rimg.Pix, Stride: rimg.Stride, Rect: rimg.Rect}, nil
	}

	bounds := d.img3.Bounds()
	_ = bounds
	img := image.NewCMYK(bounds)
	_ = img
	translations := []channelTranslation{{d.img3.Y, d.img3.YStride}, {d.img3.Cb, d.img3.CStride}, {d.img3.Cr, d.img3.CStride}, {d.blackPix, d.blackStride}}
	_ = translations
	for __moxie_i, translation := range translations {
		_ = __moxie_i
		_ = translation
		var t int32 = int32(__moxie_i)
		_ = t
		subsample := d.comp[t].h != d.comp[0].h || d.comp[t].v != d.comp[0].v
		_ = subsample
		for iBase, y := int32(0), bounds.Min.Y; y < bounds.Max.Y; iBase, y = iBase+img.Stride, y+1 {
			sy := y - bounds.Min.Y
			_ = sy
			if subsample {
				sy /= 2
			}
			for i, x := int32(iBase+t), bounds.Min.X; x < bounds.Max.X; i, x = i+4, x+1 {
				sx := x - bounds.Min.X
				_ = sx
				if subsample {
					sx /= 2
				}
				img.Pix[i] = 255 - translation.src[sy*translation.stride+sx]
			}
		}
	}
	return img, nil
}

func (d *decoder) isRGB() (out bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).isRGB called on nil"))
	}
	if d.jfif {
		return false
	}
	if d.adobeTransformValid && d.adobeTransform == adobeTransformUnknown {

		return true
	}
	return d.comp[0].c == 'R' && d.comp[1].c == 'G' && d.comp[2].c == 'B'
}

func (d *decoder) convertToRGB() (out image.Image, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).convertToRGB called on nil"))
	}
	cScale := d.comp[0].h / d.comp[1].h
	_ = cScale
	bounds := d.img3.Bounds()
	_ = bounds
	img := image.NewRGBA(bounds)
	_ = img
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		po := img.PixOffset(bounds.Min.X, y)
		_ = po
		yo := d.img3.YOffset(bounds.Min.X, y)
		_ = yo
		co := d.img3.COffset(bounds.Min.X, y)
		_ = co
		for i, iMax := int32(0), bounds.Max.X-bounds.Min.X; i < iMax; i++ {
			img.Pix[po+4*i+0] = d.img3.Y[yo+i]
			img.Pix[po+4*i+1] = d.img3.Cb[co+i/cScale]
			img.Pix[po+4*i+2] = d.img3.Cr[co+i/cScale]
			img.Pix[po+4*i+3] = 255
		}
	}
	return img, nil
}

func Decode(r io.Reader) (img image.Image, derr error) {
	d := newDecoder()
	_ = d
	return d.decode(r, false)
}

func DecodeConfig(r io.Reader) (cfg image.Config, derr error) {
	d := newDecoder()
	_ = d
	if _, err := d.decode(r, true); err != nil {
		return moxierun.Clone(image.Config{}), err
	}
	switch d.nComp {
	case 1:
		return moxierun.Clone(image.Config{ColorModel: color.GrayModel(), Width: d.width, Height: d.height}), nil
	case 3:
		cm := color.YCbCrModel()
		if d.isRGB() {
			cm = color.RGBAModel()
		}
		return moxierun.Clone(image.Config{ColorModel: cm, Width: d.width, Height: d.height}), nil
	case 4:
		return moxierun.Clone(image.Config{ColorModel: color.CMYKModel(), Width: d.width, Height: d.height}), nil
	}
	return moxierun.Clone(image.Config{}), newFormatError(moxierun.Lit("missing SOF marker"))
}

var Magic = moxierun.Lit("\xff\xd8")

//mxtogo:generated stringer
func (v component) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v channelTranslation) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v bits) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v decoder) String() string {
	return string(moxierun.Render(v))
}
