package gif

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/compress/lzw"
	"moxieout/errors"
	"moxieout/image"
	"moxieout/image/color"
	"moxieout/image/color/palette"
	"moxieout/image/draw"
	"moxieout/internal/byteorder"
	"moxieout/io"
	"moxieout/moxierun"
)

var gcLabel byte = 0xF9

var gcBlockSize byte = 0x04

func log2(x int32) (out int32) {
	for __moxie_i, v := range _log2Lookup() {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if x <= v {
			return i
		}
	}
	return -1
}

type writer interface {
	Flush() error
	io.Writer
	io.ByteWriter
}

type encoder struct {
	w                writer
	err              error
	g                GIF
	globalCT         int32
	buf              []byte
	globalColorTable []byte
	localColorTable  []byte
}

type blockWriter struct {
	e *encoder
}

func (b *blockWriter) setup() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*blockWriter).setup called on nil"))
	}
	b.e.buf[0] = 0
}

func (b *blockWriter) Flush() (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*blockWriter).Flush called on nil"))
	}
	return b.e.err
}

func (b *blockWriter) WriteByte(c byte) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*blockWriter).WriteByte called on nil"))
	}
	if b.e.err != nil {
		return b.e.err
	}

	b.e.buf[0]++
	b.e.buf[b.e.buf[0]] = c
	if b.e.buf[0] < 255 {
		return nil
	}

	b.e.write(b.e.buf)
	b.e.buf[0] = 0
	return b.e.err
}

func (b *blockWriter) Write(data []byte) (out int32, derr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*blockWriter).Write called on nil"))
	}
	for __moxie_i, c := range data {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		if err := b.WriteByte(c); err != nil {
			return i, err
		}
	}
	return int32(len(data)), nil
}

func (b *blockWriter) close() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*blockWriter).close called on nil"))
	}

	if b.e.buf[0] == 0 {
		b.e.writeByte(0)
	} else {
		n := uint32(b.e.buf[0])
		_ = n
		b.e.buf[n+1] = 0
		b.e.write(moxierun.Reslice(b.e.buf, int32(0), int32(n+2)))
	}
	b.e.flush()
}

func (e *encoder) flush() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*encoder).flush called on nil"))
	}
	if e.err != nil {
		return
	}
	e.err = e.w.Flush()
}

func (e *encoder) write(p []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*encoder).write called on nil"))
	}
	if e.err != nil {
		return
	}
	_, e.err = e.w.Write(p)
}

func (e *encoder) writeByte(b byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*encoder).writeByte called on nil"))
	}
	if e.err != nil {
		return
	}
	e.err = e.w.WriteByte(b)
}

func (e *encoder) writeHeader() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*encoder).writeHeader called on nil"))
	}
	if e.err != nil {
		return
	}
	_, e.err = io.WriteString(e.w, moxierun.Lit("GIF89a"))
	if e.err != nil {
		return
	}

	byteorder.LEPutUint16At(e.buf, 0, uint16(e.g.Config.Width))
	byteorder.LEPutUint16At(e.buf, 2, uint16(e.g.Config.Height))
	e.write(moxierun.Reslice(e.buf, int32(0), int32(4)))
	if gp, ok := moxierun.AssertOK[image.Palette](e.g.Config.ColorModel); ok && int32(len(gp)) > 0 {
		p := gp
		_ = p
		paddedSize := log2(int32(len(p)))
		_ = paddedSize
		e.buf[0] = fColorTable | uint8(paddedSize)
		e.buf[1] = e.g.BackgroundIndex
		e.buf[2] = 0x00
		e.write(moxierun.Reslice(e.buf, int32(0), int32(3)))
		var err error
		_ = err
		e.globalCT, err = encodeColorTable(moxierun.Reslice(e.globalColorTable, int32(0), int32(len(e.globalColorTable))), p, paddedSize)
		if err != nil && e.err == nil {
			e.err = err
			return
		}
		e.write(moxierun.Reslice(e.globalColorTable, int32(0), int32(e.globalCT)))
	} else {

		e.buf[0] = 0x00
		e.buf[1] = 0x00
		e.buf[2] = 0x00
		e.write(moxierun.Reslice(e.buf, int32(0), int32(3)))
	}

	if int32(len(e.g.Image)) > 1 && e.g.LoopCount >= 0 {
		e.buf[0] = 0x21
		e.buf[1] = 0xff
		e.buf[2] = 0x0b
		e.write(moxierun.Reslice(e.buf, int32(0), int32(3)))
		_, err := io.WriteString(e.w, moxierun.Lit("NETSCAPE2.0"))
		_ = err
		if err != nil && e.err == nil {
			e.err = err
			return
		}
		e.buf[0] = 0x03
		e.buf[1] = 0x01
		byteorder.LEPutUint16At(e.buf, 2, uint16(e.g.LoopCount))
		e.buf[4] = 0x00
		e.write(moxierun.Reslice(e.buf, int32(0), int32(5)))
	}
}

func encodeColorTable(dst []byte, p []color.Color, size int32) (out int32, derr error) {
	if uint32(size) >= uint32(int32(len(_log2Lookup()))) {
		return 0, errors.New(moxierun.Lit("gif: cannot encode color table with more than 256 entries"))
	}
	for __moxie_i, c := range p {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		if c == nil {
			return 0, errors.New(moxierun.Lit("gif: cannot encode color table with nil entries"))
		}
		var r, g, b uint8
		_ = r
		_ = g
		_ = b

		if rgba, ok := c.(*color.RGBA); ok {
			r, g, b = rgba.R, rgba.G, rgba.B
		} else {
			rr, gg, bb, _ := c.RGBA()
			_ = rr
			_ = gg
			_ = bb
			r, g, b = uint8(rr>>8), uint8(gg>>8), uint8(bb>>8)
		}
		dst[3*i+0] = r
		dst[3*i+1] = g
		dst[3*i+2] = b
	}
	n := _log2Lookup()[size]
	_ = n
	if n > int32(len(p)) {

		for k := int32(3 * int32(len(p))); k < 3*n; k++ {
			dst[k] = 0
		}
	}
	return 3 * n, nil
}

func (e *encoder) colorTablesMatch(localLen int32, transparentIndex int32) (out bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*encoder).colorTablesMatch called on nil"))
	}
	localSize := 3 * localLen
	_ = localSize
	if transparentIndex >= 0 {
		trOff := 3 * transparentIndex
		_ = trOff
		return bytes.Equal(moxierun.Reslice(e.globalColorTable, int32(0), int32(trOff)), moxierun.Reslice(e.localColorTable, int32(0), int32(trOff))) && bytes.Equal(moxierun.Reslice(e.globalColorTable, int32(trOff+3), int32(localSize)), moxierun.Reslice(e.localColorTable, int32(trOff+3), int32(localSize)))
	}
	return bytes.Equal(moxierun.Reslice(e.globalColorTable, int32(0), int32(localSize)), moxierun.Reslice(e.localColorTable, int32(0), int32(localSize)))
}

func (e *encoder) writeImageBlock(pm *image.Paletted, delay int32, disposal byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gif.(*encoder).writeImageBlock called on nil"))
	}
	if e.err != nil {
		return
	}
	if int32(len(pm.Palette)) == 0 {
		e.err = errors.New(moxierun.Lit("gif: cannot encode image block with empty palette"))
		return
	}
	b := pm.Bounds()
	_ = b
	if b.Min.X < 0 || b.Max.X >= 1<<16 || b.Min.Y < 0 || b.Max.Y >= 1<<16 {
		e.err = errors.New(moxierun.Lit("gif: image block is too large to encode"))
		return
	}
	if !b.In(image.Rectangle{Max: image.Point{e.g.Config.Width, e.g.Config.Height}}) {
		e.err = errors.New(moxierun.Lit("gif: image block is out of bounds"))
		return
	}
	var transparentIndex int32 = -1
	_ = transparentIndex
	for __moxie_i, c := range pm.Palette {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		if c == nil {
			e.err = errors.New(moxierun.Lit("gif: cannot encode color table with nil entries"))
			return
		}
		if _, _, _, a := c.RGBA(); a == 0 {
			transparentIndex = i
			break
		}
	}
	if delay > 0 || disposal != 0 || transparentIndex != -1 {
		e.buf[0] = sExtension
		e.buf[1] = gcLabel
		e.buf[2] = gcBlockSize
		if transparentIndex != -1 {
			e.buf[3] = 0x01 | disposal<<2
		} else {
			e.buf[3] = 0x00 | disposal<<2
		}
		byteorder.LEPutUint16At(e.buf, 4, uint16(delay))

		if transparentIndex != -1 {
			e.buf[6] = uint8(transparentIndex)
		} else {
			e.buf[6] = 0x00
		}
		e.buf[7] = 0x00
		e.write(moxierun.Reslice(e.buf, int32(0), int32(8)))
	}
	e.buf[0] = sImageDescriptor
	byteorder.LEPutUint16At(e.buf, 1, uint16(b.Min.X))
	byteorder.LEPutUint16At(e.buf, 3, uint16(b.Min.Y))
	byteorder.LEPutUint16At(e.buf, 5, uint16(b.Dx()))
	byteorder.LEPutUint16At(e.buf, 7, uint16(b.Dy()))
	e.write(moxierun.Reslice(e.buf, int32(0), int32(9)))

	paddedSize := log2(int32(len(pm.Palette)))
	_ = paddedSize
	if gp, ok := moxierun.AssertOK[image.Palette](e.g.Config.ColorModel); ok && int32(len(pm.Palette)) <= int32(len(gp)) && &gp[0] == &pm.Palette[0] {
		e.writeByte(0)
	} else {
		ct, err := encodeColorTable(moxierun.Reslice(e.localColorTable, int32(0), int32(len(e.localColorTable))), pm.Palette, paddedSize)
		_ = ct
		_ = err
		if err != nil {
			if e.err == nil {
				e.err = err
			}
			return
		}

		if ct <= e.globalCT && e.colorTablesMatch(int32(len(pm.Palette)), transparentIndex) {
			e.writeByte(0)
		} else {

			e.writeByte(fColorTable | uint8(paddedSize))
			e.write(moxierun.Reslice(e.localColorTable, int32(0), int32(ct)))
		}
	}
	litWidth := paddedSize + 1
	_ = litWidth
	if litWidth < 2 {
		litWidth = 2
	}
	e.writeByte(uint8(litWidth))
	bw := &blockWriter{e: e}
	_ = bw
	bw.setup()
	lzww := lzw.NewWriter(bw, lzw.LSB, litWidth)
	_ = lzww
	if dx := b.Dx(); dx == pm.Stride {
		_, e.err = lzww.Write(moxierun.Reslice(pm.Pix, int32(0), int32(dx*b.Dy())))
		if e.err != nil {
			lzww.Close()
			return
		}
	} else {
		for i, y := int32(0), b.Min.Y; y < b.Max.Y; i, y = i+pm.Stride, y+1 {
			_, e.err = lzww.Write(moxierun.Reslice(pm.Pix, int32(i), int32(i+dx)))
			if e.err != nil {
				lzww.Close()
				return
			}
		}
	}
	lzww.Close()
	bw.close()
}

type Options struct {
	NumColors int32
	Quantizer draw.Quantizer
	Drawer    draw.Drawer
}

func EncodeAll(w io.Writer, g *GIF) (out error) {
	if int32(len(g.Image)) == 0 {
		return errors.New(moxierun.Lit("gif: must provide at least one image"))
	}
	if int32(len(g.Image)) != int32(len(g.Delay)) {
		return errors.New(moxierun.Lit("gif: mismatched image and delay lengths"))
	}
	e := encoder{g: *g, globalColorTable: make([]byte, 3*256), localColorTable: make([]byte, 3*256)}
	_ = e
	e.buf = make([]byte, 256)

	if !moxierun.BytesEqual(e.g.Disposal, nil) && int32(len(e.g.Image)) != int32(len(e.g.Disposal)) {
		return errors.New(moxierun.Lit("gif: mismatched image and disposal lengths"))
	}
	if e.g.Config.ColorModel == nil && e.g.Config.Width == 0 && e.g.Config.Height == 0 {
		p := g.Image[0].Bounds().Max
		_ = p
		e.g.Config.Width = p.X
		e.g.Config.Height = p.Y
	} else if e.g.Config.ColorModel != nil {
		if _, ok := moxierun.AssertOK[image.Palette](e.g.Config.ColorModel); !ok {
			return errors.New(moxierun.Lit("gif: GIF color model must be an image.Palette"))
		}
	}
	if ww, ok := w.(writer); ok {
		e.w = ww
	} else {
		e.w = bufio.NewWriter(w)
	}
	e.writeHeader()
	for __moxie_i, pm := range g.Image {
		_ = __moxie_i
		_ = pm
		var i int32 = int32(__moxie_i)
		_ = i
		disposal := uint8(0)
		_ = disposal
		if !moxierun.BytesEqual(g.Disposal, nil) {
			disposal = g.Disposal[i]
		}
		e.writeImageBlock(pm, g.Delay[i], disposal)
	}
	e.writeByte(sTrailer)
	e.flush()
	return e.err
}

func Encode(w io.Writer, m image.Image, o *Options) (out error) {

	b := m.Bounds()
	_ = b
	if b.Dx() >= 1<<16 || b.Dy() >= 1<<16 {
		return errors.New(moxierun.Lit("gif: image is too large to encode"))
	}
	opts := Options{}
	_ = opts
	if o != nil {
		opts = *o
	}
	if opts.NumColors < 1 || 256 < opts.NumColors {
		opts.NumColors = 256
	}
	if opts.Drawer == nil {
		opts.Drawer = draw.FloydSteinberg()
	}
	var pm *image.Paletted
	_ = pm
	if okv, okok := m.(*image.Paletted); okok {
		pm = okv
	}

	if pm == nil || int32(len(pm.Palette)) > opts.NumColors {

		pm = image.NewPaletted(b, moxierun.Reslice(palette.Plan9(), int32(0), int32(opts.NumColors)))
		if opts.Quantizer != nil {
			pm.Palette = opts.Quantizer.Quantize(make([]color.Color, 0, opts.NumColors), m)
		}
		opts.Drawer.Draw(pm, b, m, b.Min)
	}

	if pm.Rect.Min != (image.Point{}) {
		dup := *pm
		_ = dup
		dup.Rect = dup.Rect.Sub(dup.Rect.Min)
		pm = &dup
	}
	return EncodeAll(w, &GIF{Image: []*image.Paletted{pm}, Delay: []int32{0}, Config: image.Config{ColorModel: &pm.Palette, Width: b.Dx(), Height: b.Dy()}})
}

var log2LookupTbl []int32

func _log2Lookup() (r []int32) { return log2LookupTbl }

//mxtogo:generated stringer
func (v encoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v blockWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Options) String() string {
	return string(moxierun.Render(v))
}
