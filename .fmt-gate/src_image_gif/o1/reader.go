package gif

import (
	"moxieout/bufio"
	"moxieout/compress/lzw"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/image"
	"moxieout/image/color"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type reader interface {
	io.Reader
	io.ByteReader
}

var fColorTable byte = 1 << 7

var fInterlace byte = 1 << 6

var fColorTableBitsMask byte = 7

var gcTransparentColorSet byte = 1 << 0

var gcDisposalMethodMask byte = 7 << 2

var DisposalNone byte = 0x01

var DisposalBackground byte = 0x02

var DisposalPrevious byte = 0x03

var sExtension byte = 0x21

var sImageDescriptor byte = 0x2C

var sTrailer byte = 0x3B

var eText byte = 0x01

var eGraphicControl byte = 0xF9

var eComment byte = 0xFE

var eApplication byte = 0xFF

var gifScratchLen int32 = 1024

func (d *decoder) readScratch(n int32) (err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*decoder).readScratch called on nil"))
	}
	d.tmp = moxierun.Resize(d.tmp, n)
	err = readFull(d.r, d.tmp)
	d.tmp = moxierun.Resize(d.tmp, gifScratchLen)
	return
}

func readFull(r io.Reader, b []byte) (out error) {
	_, err := io.ReadFull(r, b)
	_ = err
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return err
}

func readByte(r io.ByteReader) (out byte, derr error) {
	b, err := r.ReadByte()
	_ = b
	_ = err
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return b, err
}

type decoder struct {
	r                   reader
	vers                []byte
	width               int32
	height              int32
	loopCount           int32
	delayTime           int32
	backgroundIndex     byte
	disposalMethod      byte
	imageFields         byte
	transparentIndex    byte
	hasTransparentIndex bool
	globalColorTable    []color.Color
	delay               []int32
	disposal            []byte
	image               []*image.Paletted
	tmp                 []byte
}

type blockReader struct {
	d   *decoder
	i   uint8
	j   uint8
	err error
}

func (b *blockReader) fill() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*blockReader).fill called on nil"))
	}
	if b.err != nil {
		return
	}
	b.j, b.err = readByte(b.d.r)
	if b.j == 0 && b.err == nil {
		b.err = io.EOF
	}
	if b.err != nil {
		return
	}
	b.i = 0
	b.err = b.d.readScratch(int32(b.j))
	if b.err != nil {
		b.j = 0
	}
}

func (b *blockReader) ReadByte() (out byte, derr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*blockReader).ReadByte called on nil"))
	}
	if b.i == b.j {
		b.fill()
		if b.err != nil {
			return 0, b.err
		}
	}
	c := b.d.tmp[b.i]
	_ = c
	b.i++
	return c, nil
}

func (b *blockReader) Read(p []byte) (out int32, derr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*blockReader).Read called on nil"))
	}
	if int32(len(p)) == 0 || b.err != nil {
		return 0, b.err
	}
	if b.i == b.j {
		b.fill()
		if b.err != nil {
			return 0, b.err
		}
	}
	var n int32 = int32(copy(p, moxierun.Reslice(b.d.tmp, int32(b.i), int32(b.j))))
	_ = n
	b.i += uint8(n)
	return n, nil
}

func (b *blockReader) close() (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*blockReader).close called on nil"))
	}
	if b.err == io.EOF {

		return nil
	} else if b.err != nil {

		return b.err
	}
	if b.i == b.j {

		b.fill()
		if b.err == io.EOF {
			return nil
		} else if b.err != nil {
			return b.err
		} else if b.j > 1 {
			return errTooMuch
		}
	}

	b.fill()
	if b.err == io.EOF {
		return nil
	} else if b.err != nil {
		return b.err
	}
	return errTooMuch
}

func (d *decoder) decode(r io.Reader, configOnly bool, keepAllFrames bool) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*decoder).decode called on nil"))
	}

	if rr, ok := r.(reader); ok {
		d.r = rr
	} else {
		d.r = bufio.NewReader(r)
	}
	d.loopCount = -1
	err := d.readHeaderAndScreenDescriptor()
	_ = err
	if err != nil {
		return err
	}
	if configOnly {
		return nil
	}
	var c byte
	_ = c
	var rerr error
	_ = rerr
	for {
		c, rerr = readByte(d.r)
		if rerr != nil {
			return fmt.Errorf(moxierun.Lit("gif: reading frames: %v"), rerr)
		}
		switch c {
		case sExtension:
			if rerr = d.readExtension(); rerr != nil {
				return rerr
			}
		case sImageDescriptor:
			if rerr = d.readImageDescriptor(keepAllFrames); rerr != nil {
				return rerr
			}
			if !keepAllFrames && int32(len(d.image)) == 1 {
				return nil
			}
		case sTrailer:
			if int32(len(d.image)) == 0 {
				return fmt.Errorf(moxierun.Lit("gif: missing image data"))
			}
			return nil
		default:
			return fmt.Errorf(moxierun.Lit("gif: unknown block type: 0x%.2x"), c)
		}
	}
	panic("moxie: unreachable")
}

func (d *decoder) readHeaderAndScreenDescriptor() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*decoder).readHeaderAndScreenDescriptor called on nil"))
	}
	err := d.readScratch(13)
	_ = err
	if err != nil {
		return fmt.Errorf(moxierun.Lit("gif: reading header: %v"), err)
	}
	d.vers = moxierun.Push([]byte(nil), moxierun.Reslice(d.tmp, int32(0), int32(6))...)
	if !moxierun.BytesEqual(d.vers, moxierun.Lit("GIF87a")) && !moxierun.BytesEqual(d.vers, moxierun.Lit("GIF89a")) {
		return fmt.Errorf(moxierun.Lit("gif: can't recognize format %q"), d.vers)
	}
	d.width = int32(d.tmp[6]) + int32(d.tmp[7])<<8
	d.height = int32(d.tmp[8]) + int32(d.tmp[9])<<8
	if fields := d.tmp[10]; fields&fColorTable != 0 {
		d.backgroundIndex = d.tmp[11]

		if d.globalColorTable, err = d.readColorTable(fields); err != nil {
			return err
		}
	}

	return nil
}

func (d *decoder) readColorTable(fields byte) (out []color.Color, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*decoder).readColorTable called on nil"))
	}
	var n int32 = 1 << (1 + uint32(fields&fColorTableBitsMask))
	_ = n
	err := d.readScratch(3 * n)
	_ = err
	if err != nil {
		return nil, fmt.Errorf(moxierun.Lit("gif: reading color table: %s"), err)
	}
	var (
		j int32 = int32(0)
		p       = make([]color.Color, n)
	)
	_ = j
	_ = p
	for __moxie_i := range p {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		p[i] = &color.RGBA{d.tmp[j+0], d.tmp[j+1], d.tmp[j+2], 0xFF}
		j += 3
	}
	return moxierun.Clone(p), nil
}

func (d *decoder) readExtension() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*decoder).readExtension called on nil"))
	}
	extension, err := readByte(d.r)
	_ = extension
	_ = err
	if err != nil {
		return fmt.Errorf(moxierun.Lit("gif: reading extension: %v"), err)
	}
	var size int32 = 0
	_ = size
	switch extension {
	case eText:
		size = 13
	case eGraphicControl:
		return d.readGraphicControl()
	case eComment:

	case eApplication:
		b, berr := readByte(d.r)
		if berr != nil {
			return fmt.Errorf(moxierun.Lit("gif: reading extension: %v"), berr)
		}

		size = int32(b)
	default:
		return fmt.Errorf(moxierun.Lit("gif: unknown extension 0x%.2x"), extension)
	}
	if size > 0 {
		if serr := d.readScratch(int32(size)); serr != nil {
			return fmt.Errorf(moxierun.Lit("gif: reading extension: %v"), serr)
		}
	}

	if extension == eApplication && moxierun.BytesEqual(moxierun.Reslice(d.tmp, int32(0), int32(size)), moxierun.Lit("NETSCAPE2.0")) {
		n, nerr := d.readBlock()
		_ = n
		_ = nerr
		if nerr != nil {
			return fmt.Errorf(moxierun.Lit("gif: reading extension: %v"), nerr)
		}
		if n == 0 {
			return nil
		}
		if n == 3 && d.tmp[0] == 1 {
			d.loopCount = int32(d.tmp[1]) | int32(d.tmp[2])<<8
		}
	}
	var blkLen int32
	_ = blkLen
	var blkErr error
	_ = blkErr
	for {
		blkLen, blkErr = d.readBlock()
		if blkErr != nil {
			return fmt.Errorf(moxierun.Lit("gif: reading extension: %v"), blkErr)
		}
		if blkLen == 0 {
			return nil
		}
	}
	panic("moxie: unreachable")
}

func (d *decoder) readGraphicControl() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*decoder).readGraphicControl called on nil"))
	}
	if err := d.readScratch(6); err != nil {
		return fmt.Errorf(moxierun.Lit("gif: can't read graphic control: %s"), err)
	}
	if d.tmp[0] != 4 {
		return fmt.Errorf(moxierun.Lit("gif: invalid graphic control extension block size: %d"), d.tmp[0])
	}
	flags := d.tmp[1]
	_ = flags
	d.disposalMethod = (flags & gcDisposalMethodMask) >> 2
	d.delayTime = int32(d.tmp[2]) | int32(d.tmp[3])<<8
	if flags&gcTransparentColorSet != 0 {
		d.transparentIndex = d.tmp[4]
		d.hasTransparentIndex = true
	}
	if d.tmp[5] != 0 {
		return fmt.Errorf(moxierun.Lit("gif: invalid graphic control extension block terminator: %d"), d.tmp[5])
	}
	return nil
}

func (d *decoder) readImageDescriptor(keepAllFrames bool) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*decoder).readImageDescriptor called on nil"))
	}
	m, err := d.newImageFromDescriptor()
	_ = m
	_ = err
	if err != nil {
		return err
	}
	useLocalColorTable := d.imageFields&fColorTable != 0
	_ = useLocalColorTable
	if useLocalColorTable {
		m.Palette, err = d.readColorTable(d.imageFields)
		if err != nil {
			return err
		}
	} else {
		if d.globalColorTable == nil {
			return errors.New(moxierun.Lit("gif: no color table"))
		}
		m.Palette = d.globalColorTable
	}
	if d.hasTransparentIndex {
		if !useLocalColorTable {

			m.Palette = moxierun.Push([]color.Color(nil), d.globalColorTable...)
		}
		if ti := int32(d.transparentIndex); ti < int32(len(m.Palette)) {
			m.Palette[ti] = &color.RGBA{}
		} else {

			p := make([]color.Color, ti+1)
			_ = p
			copy(p, m.Palette)
			for i := int32(int32(len(m.Palette))); i < int32(len(p)); i++ {
				p[i] = &color.RGBA{}
			}
			m.Palette = p
		}
	}
	litWidth, err := readByte(d.r)
	_ = litWidth
	_ = err
	if err != nil {
		return fmt.Errorf(moxierun.Lit("gif: reading image data: %v"), err)
	}
	if litWidth < 2 || litWidth > 8 {
		return fmt.Errorf(moxierun.Lit("gif: pixel size in decode out of range: %d"), litWidth)
	}

	br := &blockReader{d: d}
	_ = br
	lzwr := lzw.NewReader(br, lzw.LSB, int32(litWidth))
	_ = lzwr
	defer lzwr.Close()
	if err = readFull(lzwr, m.Pix); err != nil {
		if err != io.ErrUnexpectedEOF {
			return fmt.Errorf(moxierun.Lit("gif: reading image data: %v"), err)
		}
		return errNotEnough
	}

	if n, rerr := lzwr.Read(moxierun.Reslice(d.tmp, int32(256), int32(257))); n != 0 || (rerr != io.EOF && rerr != io.ErrUnexpectedEOF) {
		if rerr != nil {
			return fmt.Errorf(moxierun.Lit("gif: reading image data: %v"), rerr)
		}
		return errTooMuch
	}

	if rerr := br.close(); rerr == errTooMuch {
		return errTooMuch
	} else if rerr != nil {
		return fmt.Errorf(moxierun.Lit("gif: reading image data: %v"), rerr)
	}

	if int32(len(m.Palette)) < 256 {
		for _, pixel := range m.Pix {
			_ = pixel
			if int32(pixel) >= int32(len(m.Palette)) {
				return errBadPixel
			}
		}
	}

	if d.imageFields&fInterlace != 0 {
		uninterlace(m)
	}
	if keepAllFrames || int32(len(d.image)) == 0 {
		d.image = moxierun.Push(d.image, m)
		d.delay = moxierun.Push(d.delay, d.delayTime)
		d.disposal = moxierun.Push(d.disposal, d.disposalMethod)
	}

	d.delayTime = 0
	d.hasTransparentIndex = false
	return nil
}

func (d *decoder) newImageFromDescriptor() (out *image.Paletted, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*decoder).newImageFromDescriptor called on nil"))
	}
	if err := d.readScratch(9); err != nil {
		return nil, fmt.Errorf(moxierun.Lit("gif: can't read image descriptor: %s"), err)
	}
	left := int32(d.tmp[0]) + int32(d.tmp[1])<<8
	_ = left
	top := int32(d.tmp[2]) + int32(d.tmp[3])<<8
	_ = top
	width := int32(d.tmp[4]) + int32(d.tmp[5])<<8
	_ = width
	height := int32(d.tmp[6]) + int32(d.tmp[7])<<8
	_ = height
	d.imageFields = d.tmp[8]

	if left+width > d.width || top+height > d.height {
		return nil, errors.New(moxierun.Lit("gif: frame bounds larger than image bounds"))
	}
	return image.NewPaletted(image.Rectangle{Min: image.Point{left, top}, Max: image.Point{left + width, top + height}}, nil), nil
}

func (d *decoder) readBlock() (out int32, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*decoder).readBlock called on nil"))
	}
	n, err := readByte(d.r)
	_ = n
	_ = err
	if n == 0 || err != nil {
		return 0, err
	}
	if rerr := d.readScratch(int32(n)); rerr != nil {
		return 0, rerr
	}
	return int32(n), nil
}

type interlaceScan struct {
	skip  int32
	start int32
}

func uninterlace(m *image.Paletted) {
	var nPix []uint8
	_ = nPix
	dx := func() int32 {
		__moxie_recv := m.Bounds()
		_ = __moxie_recv
		return __moxie_recv.Dx()
	}()
	_ = dx
	dy := func() int32 {
		__moxie_recv := m.Bounds()
		_ = __moxie_recv
		return __moxie_recv.Dy()
	}()
	_ = dy
	nPix = make([]uint8, dx*dy)
	var offset int32 = 0
	_ = offset
	for _, pass := range _interlacing() {
		_ = pass
		nOffset := pass.start * dx
		_ = nOffset
		for y := pass.start; y < dy; y += pass.skip {
			mxutil.CopyRange(nPix, nOffset, m.Pix, offset, dx)
			offset += dx
			nOffset += dx * pass.skip
		}
	}
	m.Pix = nPix
}

func Decode(r io.Reader) (img image.Image, derr error) {
	d := decoder{tmp: make([]byte, gifScratchLen)}
	_ = d
	if err := d.decode(r, false, false); err != nil {
		return nil, err
	}
	return d.image[0], nil
}

type GIF struct {
	Image           []*image.Paletted
	Delay           []int32
	LoopCount       int32
	Disposal        []byte
	Config          image.Config
	BackgroundIndex byte
}

func DecodeAll(r io.Reader) (out *GIF, derr error) {
	d := decoder{tmp: make([]byte, gifScratchLen)}
	_ = d
	if err := d.decode(r, false, true); err != nil {
		return nil, err
	}
	gif := &GIF{Image: d.image, LoopCount: d.loopCount, Delay: d.delay, Disposal: d.disposal, Config: image.Config{ColorModel: func() color.Model {
		__moxie_iface_tmp := image.Palette(d.globalColorTable)
		return &__moxie_iface_tmp
	}(), Width: d.width, Height: d.height}, BackgroundIndex: d.backgroundIndex}
	_ = gif
	return gif, nil
}

func DecodeConfig(r io.Reader) (cfg image.Config, derr error) {
	d := decoder{tmp: make([]byte, gifScratchLen)}
	_ = d
	if err := d.decode(r, true, false); err != nil {
		return moxierun.Clone(image.Config{}), err
	}
	return moxierun.Clone(image.Config{ColorModel: func() color.Model {
		__moxie_iface_tmp := image.Palette(d.globalColorTable)
		return &__moxie_iface_tmp
	}(), Width: d.width, Height: d.height}), nil
}

var Magic = moxierun.Lit("GIF8?a")

var errBadPixel error

var errNotEnough error

var errTooMuch error

func init() {
	log2LookupTbl = []int32{2, 4, 8, 16, 32, 64, 128, 256}
	interlacingTbl = []interlaceScan{{8, 0}, {8, 4}, {4, 2}, {2, 1}}

	errNotEnough = errors.New(moxierun.Lit("gif: not enough image data"))
	errTooMuch = errors.New(moxierun.Lit("gif: too much image data"))
	errBadPixel = errors.New(moxierun.Lit("gif: invalid pixel value"))
}

var interlacingTbl []interlaceScan

func _interlacing() (r []interlaceScan) { return interlacingTbl }

//mxtogo:generated stringer
func (v decoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v blockReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v interlaceScan) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v GIF) String() string {
	return string(moxierun.Render(v))
}
