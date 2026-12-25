package image

import (
	"moxieout/image/color"
	"moxieout/moxierun"
)

type Config struct {
	ColorModel color.Model
	Width      int32
	Height     int32
}

type Image interface {
	ColorModel() color.Model
	Bounds() Rectangle
	At(x int32, y int32) color.Color
}

type RGBA64Image interface {
	RGBA64At(x int32, y int32) color.RGBA64
	Image
}

type PalettedImage interface {
	ColorIndexAt(x int32, y int32) uint8
	Image
}

func pixelBufferLength(bytesPerPixel int32, r Rectangle, imageTypeName []byte) (out int32) {
	totalLength := mul3NonNeg(bytesPerPixel, r.Dx(), r.Dy())
	_ = totalLength
	if totalLength < 0 {
		moxierun.Fatal(moxierun.Push(moxierun.Push(moxierun.Lit("image: New"), imageTypeName...), moxierun.Lit(" Rectangle has huge or negative dimensions")...))
	}
	return totalLength
}

type RGBA struct {
	Pix    []uint8
	Stride int32
	Rect   Rectangle
}

func (p *RGBA) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA).ColorModel called on nil"))
	}
	return color.RGBAModel()
}

func (p *RGBA) Bounds() (out Rectangle) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA).Bounds called on nil"))
	}
	return p.Rect
}

func (p *RGBA) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA).At called on nil"))
	}
	c := p.RGBAAt(x, y)
	_ = c
	return &c
}

func (p *RGBA) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA).RGBA64At called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.RGBA64{}
	}
	i := p.PixOffset(x, y)
	_ = i
	r := uint16(p.Pix[i+0])
	_ = r
	g := uint16(p.Pix[i+1])
	_ = g
	b := uint16(p.Pix[i+2])
	_ = b
	a := uint16(p.Pix[i+3])
	_ = a
	return color.RGBA64{(r << 8) | r, (g << 8) | g, (b << 8) | b, (a << 8) | a}
}

func (p *RGBA) RGBAAt(x int32, y int32) (out color.RGBA) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA).RGBAAt called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.RGBA{}
	}
	i := p.PixOffset(x, y)
	_ = i
	return color.RGBA{p.Pix[i+0], p.Pix[i+1], p.Pix[i+2], p.Pix[i+3]}
}

func (p *RGBA) PixOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA).PixOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.Stride + (x-p.Rect.Min.X)*4
}

func (p *RGBA) Set(x int32, y int32, c color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA).Set called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	c1 := color.RGBAModel().Convert(c).(*color.RGBA)
	_ = c1
	p.Pix[i+0] = c1.R
	p.Pix[i+1] = c1.G
	p.Pix[i+2] = c1.B
	p.Pix[i+3] = c1.A
}

func (p *RGBA) SetRGBA64(x int32, y int32, c color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA).SetRGBA64 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = uint8(c.R >> 8)
	p.Pix[i+1] = uint8(c.G >> 8)
	p.Pix[i+2] = uint8(c.B >> 8)
	p.Pix[i+3] = uint8(c.A >> 8)
}

func (p *RGBA) SetRGBA(x int32, y int32, c color.RGBA) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA).SetRGBA called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = c.R
	p.Pix[i+1] = c.G
	p.Pix[i+2] = c.B
	p.Pix[i+3] = c.A
}

func (p *RGBA) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &RGBA{}
	}
	i := p.PixOffset(r.Min.X, r.Min.Y)
	_ = i
	return &RGBA{Pix: moxierun.Reslice(p.Pix, int32(i), int32(len(p.Pix))), Stride: p.Stride, Rect: r}
}

func (p *RGBA) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA).Opaque called on nil"))
	}
	if p.Rect.Empty() {
		return true
	}
	var (
		i0 int32 = int32(3)
		i1       = p.Rect.Dx() * 4
	)
	_ = i0
	_ = i1
	for y := p.Rect.Min.Y; y < p.Rect.Max.Y; y++ {
		for i := int32(i0); i < i1; i += 4 {
			if p.Pix[i] != 0xff {
				return false
			}
		}
		i0 += p.Stride
		i1 += p.Stride
	}
	return true
}

func NewRGBA(r Rectangle) (out *RGBA) {
	return &RGBA{Pix: make([]uint8, pixelBufferLength(4, r, moxierun.Lit("RGBA"))), Stride: 4 * r.Dx(), Rect: r}
}

type RGBA64 struct {
	Pix    []uint8
	Stride int32
	Rect   Rectangle
}

func (p *RGBA64) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA64).ColorModel called on nil"))
	}
	return color.RGBA64Model()
}

func (p *RGBA64) Bounds() (out Rectangle) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA64).Bounds called on nil"))
	}
	return p.Rect
}

func (p *RGBA64) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA64).At called on nil"))
	}
	c := p.RGBA64At(x, y)
	_ = c
	return &c
}

func (p *RGBA64) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA64).RGBA64At called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.RGBA64{}
	}
	i := p.PixOffset(x, y)
	_ = i
	return color.RGBA64{uint16(p.Pix[i+0])<<8 | uint16(p.Pix[i+1]), uint16(p.Pix[i+2])<<8 | uint16(p.Pix[i+3]), uint16(p.Pix[i+4])<<8 | uint16(p.Pix[i+5]), uint16(p.Pix[i+6])<<8 | uint16(p.Pix[i+7])}
}

func (p *RGBA64) PixOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA64).PixOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.Stride + (x-p.Rect.Min.X)*8
}

func (p *RGBA64) Set(x int32, y int32, c color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA64).Set called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	c1 := color.RGBA64Model().Convert(c).(*color.RGBA64)
	_ = c1
	p.Pix[i+0] = uint8(c1.R >> 8)
	p.Pix[i+1] = uint8(c1.R)
	p.Pix[i+2] = uint8(c1.G >> 8)
	p.Pix[i+3] = uint8(c1.G)
	p.Pix[i+4] = uint8(c1.B >> 8)
	p.Pix[i+5] = uint8(c1.B)
	p.Pix[i+6] = uint8(c1.A >> 8)
	p.Pix[i+7] = uint8(c1.A)
}

func (p *RGBA64) SetRGBA64(x int32, y int32, c color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA64).SetRGBA64 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = uint8(c.R >> 8)
	p.Pix[i+1] = uint8(c.R)
	p.Pix[i+2] = uint8(c.G >> 8)
	p.Pix[i+3] = uint8(c.G)
	p.Pix[i+4] = uint8(c.B >> 8)
	p.Pix[i+5] = uint8(c.B)
	p.Pix[i+6] = uint8(c.A >> 8)
	p.Pix[i+7] = uint8(c.A)
}

func (p *RGBA64) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA64).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &RGBA64{}
	}
	i := p.PixOffset(r.Min.X, r.Min.Y)
	_ = i
	return &RGBA64{Pix: moxierun.Reslice(p.Pix, int32(i), int32(len(p.Pix))), Stride: p.Stride, Rect: r}
}

func (p *RGBA64) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*RGBA64).Opaque called on nil"))
	}
	if p.Rect.Empty() {
		return true
	}
	var (
		i0 int32 = int32(6)
		i1       = p.Rect.Dx() * 8
	)
	_ = i0
	_ = i1
	for y := p.Rect.Min.Y; y < p.Rect.Max.Y; y++ {
		for i := int32(i0); i < i1; i += 8 {
			if p.Pix[i+0] != 0xff || p.Pix[i+1] != 0xff {
				return false
			}
		}
		i0 += p.Stride
		i1 += p.Stride
	}
	return true
}

func NewRGBA64(r Rectangle) (out *RGBA64) {
	return &RGBA64{Pix: make([]uint8, pixelBufferLength(8, r, moxierun.Lit("RGBA64"))), Stride: 8 * r.Dx(), Rect: r}
}

type NRGBA struct {
	Pix    []uint8
	Stride int32
	Rect   Rectangle
}

func (p *NRGBA) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA).ColorModel called on nil"))
	}
	return color.NRGBAModel()
}

func (p *NRGBA) Bounds() (out Rectangle) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA).Bounds called on nil"))
	}
	return p.Rect
}

func (p *NRGBA) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA).At called on nil"))
	}
	c := p.NRGBAAt(x, y)
	_ = c
	return &c
}

func (p *NRGBA) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA).RGBA64At called on nil"))
	}
	r, g, b, a := func() (uint32, uint32, uint32, uint32) {
		__moxie_recv := p.NRGBAAt(x, y)
		_ = __moxie_recv
		return __moxie_recv.RGBA()
	}()
	_ = r
	_ = g
	_ = b
	_ = a
	return color.RGBA64{uint16(r), uint16(g), uint16(b), uint16(a)}
}

func (p *NRGBA) NRGBAAt(x int32, y int32) (out color.NRGBA) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA).NRGBAAt called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.NRGBA{}
	}
	i := p.PixOffset(x, y)
	_ = i
	return color.NRGBA{p.Pix[i+0], p.Pix[i+1], p.Pix[i+2], p.Pix[i+3]}
}

func (p *NRGBA) PixOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA).PixOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.Stride + (x-p.Rect.Min.X)*4
}

func (p *NRGBA) Set(x int32, y int32, c color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA).Set called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	c1 := color.NRGBAModel().Convert(c).(*color.NRGBA)
	_ = c1
	p.Pix[i+0] = c1.R
	p.Pix[i+1] = c1.G
	p.Pix[i+2] = c1.B
	p.Pix[i+3] = c1.A
}

func (p *NRGBA) SetRGBA64(x int32, y int32, c color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA).SetRGBA64 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	r, g, b, a := uint32(c.R), uint32(c.G), uint32(c.B), uint32(c.A)
	_ = r
	_ = g
	_ = b
	_ = a
	if (a != 0) && (a != 0xffff) {
		r = (r * 0xffff) / a
		g = (g * 0xffff) / a
		b = (b * 0xffff) / a
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = uint8(r >> 8)
	p.Pix[i+1] = uint8(g >> 8)
	p.Pix[i+2] = uint8(b >> 8)
	p.Pix[i+3] = uint8(a >> 8)
}

func (p *NRGBA) SetNRGBA(x int32, y int32, c color.NRGBA) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA).SetNRGBA called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = c.R
	p.Pix[i+1] = c.G
	p.Pix[i+2] = c.B
	p.Pix[i+3] = c.A
}

func (p *NRGBA) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &NRGBA{}
	}
	i := p.PixOffset(r.Min.X, r.Min.Y)
	_ = i
	return &NRGBA{Pix: moxierun.Reslice(p.Pix, int32(i), int32(len(p.Pix))), Stride: p.Stride, Rect: r}
}

func (p *NRGBA) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA).Opaque called on nil"))
	}
	if p.Rect.Empty() {
		return true
	}
	var (
		i0 int32 = int32(3)
		i1       = p.Rect.Dx() * 4
	)
	_ = i0
	_ = i1
	for y := p.Rect.Min.Y; y < p.Rect.Max.Y; y++ {
		for i := int32(i0); i < i1; i += 4 {
			if p.Pix[i] != 0xff {
				return false
			}
		}
		i0 += p.Stride
		i1 += p.Stride
	}
	return true
}

func NewNRGBA(r Rectangle) (out *NRGBA) {
	return &NRGBA{Pix: make([]uint8, pixelBufferLength(4, r, moxierun.Lit("NRGBA"))), Stride: 4 * r.Dx(), Rect: r}
}

type NRGBA64 struct {
	Pix    []uint8
	Stride int32
	Rect   Rectangle
}

func (p *NRGBA64) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA64).ColorModel called on nil"))
	}
	return color.NRGBA64Model()
}

func (p *NRGBA64) Bounds() (out Rectangle) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA64).Bounds called on nil"))
	}
	return p.Rect
}

func (p *NRGBA64) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA64).At called on nil"))
	}
	c := p.NRGBA64At(x, y)
	_ = c
	return &c
}

func (p *NRGBA64) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA64).RGBA64At called on nil"))
	}
	r, g, b, a := func() (uint32, uint32, uint32, uint32) {
		__moxie_recv := p.NRGBA64At(x, y)
		_ = __moxie_recv
		return __moxie_recv.RGBA()
	}()
	_ = r
	_ = g
	_ = b
	_ = a
	return color.RGBA64{uint16(r), uint16(g), uint16(b), uint16(a)}
}

func (p *NRGBA64) NRGBA64At(x int32, y int32) (out color.NRGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA64).NRGBA64At called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.NRGBA64{}
	}
	i := p.PixOffset(x, y)
	_ = i
	return color.NRGBA64{uint16(p.Pix[i+0])<<8 | uint16(p.Pix[i+1]), uint16(p.Pix[i+2])<<8 | uint16(p.Pix[i+3]), uint16(p.Pix[i+4])<<8 | uint16(p.Pix[i+5]), uint16(p.Pix[i+6])<<8 | uint16(p.Pix[i+7])}
}

func (p *NRGBA64) PixOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA64).PixOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.Stride + (x-p.Rect.Min.X)*8
}

func (p *NRGBA64) Set(x int32, y int32, c color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA64).Set called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	c1 := color.NRGBA64Model().Convert(c).(*color.NRGBA64)
	_ = c1
	p.Pix[i+0] = uint8(c1.R >> 8)
	p.Pix[i+1] = uint8(c1.R)
	p.Pix[i+2] = uint8(c1.G >> 8)
	p.Pix[i+3] = uint8(c1.G)
	p.Pix[i+4] = uint8(c1.B >> 8)
	p.Pix[i+5] = uint8(c1.B)
	p.Pix[i+6] = uint8(c1.A >> 8)
	p.Pix[i+7] = uint8(c1.A)
}

func (p *NRGBA64) SetRGBA64(x int32, y int32, c color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA64).SetRGBA64 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	r, g, b, a := uint32(c.R), uint32(c.G), uint32(c.B), uint32(c.A)
	_ = r
	_ = g
	_ = b
	_ = a
	if (a != 0) && (a != 0xffff) {
		r = (r * 0xffff) / a
		g = (g * 0xffff) / a
		b = (b * 0xffff) / a
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = uint8(r >> 8)
	p.Pix[i+1] = uint8(r)
	p.Pix[i+2] = uint8(g >> 8)
	p.Pix[i+3] = uint8(g)
	p.Pix[i+4] = uint8(b >> 8)
	p.Pix[i+5] = uint8(b)
	p.Pix[i+6] = uint8(a >> 8)
	p.Pix[i+7] = uint8(a)
}

func (p *NRGBA64) SetNRGBA64(x int32, y int32, c color.NRGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA64).SetNRGBA64 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = uint8(c.R >> 8)
	p.Pix[i+1] = uint8(c.R)
	p.Pix[i+2] = uint8(c.G >> 8)
	p.Pix[i+3] = uint8(c.G)
	p.Pix[i+4] = uint8(c.B >> 8)
	p.Pix[i+5] = uint8(c.B)
	p.Pix[i+6] = uint8(c.A >> 8)
	p.Pix[i+7] = uint8(c.A)
}

func (p *NRGBA64) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA64).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &NRGBA64{}
	}
	i := p.PixOffset(r.Min.X, r.Min.Y)
	_ = i
	return &NRGBA64{Pix: moxierun.Reslice(p.Pix, int32(i), int32(len(p.Pix))), Stride: p.Stride, Rect: r}
}

func (p *NRGBA64) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NRGBA64).Opaque called on nil"))
	}
	if p.Rect.Empty() {
		return true
	}
	var (
		i0 int32 = int32(6)
		i1       = p.Rect.Dx() * 8
	)
	_ = i0
	_ = i1
	for y := p.Rect.Min.Y; y < p.Rect.Max.Y; y++ {
		for i := int32(i0); i < i1; i += 8 {
			if p.Pix[i+0] != 0xff || p.Pix[i+1] != 0xff {
				return false
			}
		}
		i0 += p.Stride
		i1 += p.Stride
	}
	return true
}

func NewNRGBA64(r Rectangle) (out *NRGBA64) {
	return &NRGBA64{Pix: make([]uint8, pixelBufferLength(8, r, moxierun.Lit("NRGBA64"))), Stride: 8 * r.Dx(), Rect: r}
}

type Alpha struct {
	Pix    []uint8
	Stride int32
	Rect   Rectangle
}

func (p *Alpha) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha).ColorModel called on nil"))
	}
	return color.AlphaModel()
}

func (p *Alpha) Bounds() (out Rectangle) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha).Bounds called on nil"))
	}
	return p.Rect
}

func (p *Alpha) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha).At called on nil"))
	}
	c := p.AlphaAt(x, y)
	_ = c
	return &c
}

func (p *Alpha) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha).RGBA64At called on nil"))
	}
	a := uint16(p.AlphaAt(x, y).A)
	_ = a
	a |= a << 8
	return color.RGBA64{a, a, a, a}
}

func (p *Alpha) AlphaAt(x int32, y int32) (out color.Alpha) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha).AlphaAt called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.Alpha{}
	}
	i := p.PixOffset(x, y)
	_ = i
	return color.Alpha{p.Pix[i]}
}

func (p *Alpha) PixOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha).PixOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.Stride + (x-p.Rect.Min.X)*1
}

func (p *Alpha) Set(x int32, y int32, c color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha).Set called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i] = color.AlphaModel().Convert(c).(*color.Alpha).A
}

func (p *Alpha) SetRGBA64(x int32, y int32, c color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha).SetRGBA64 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i] = uint8(c.A >> 8)
}

func (p *Alpha) SetAlpha(x int32, y int32, c color.Alpha) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha).SetAlpha called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i] = c.A
}

func (p *Alpha) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &Alpha{}
	}
	i := p.PixOffset(r.Min.X, r.Min.Y)
	_ = i
	return &Alpha{Pix: moxierun.Reslice(p.Pix, int32(i), int32(len(p.Pix))), Stride: p.Stride, Rect: r}
}

func (p *Alpha) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha).Opaque called on nil"))
	}
	if p.Rect.Empty() {
		return true
	}
	var (
		i0 int32 = int32(0)
		i1       = p.Rect.Dx()
	)
	_ = i0
	_ = i1
	for y := p.Rect.Min.Y; y < p.Rect.Max.Y; y++ {
		for i := int32(i0); i < i1; i++ {
			if p.Pix[i] != 0xff {
				return false
			}
		}
		i0 += p.Stride
		i1 += p.Stride
	}
	return true
}

func NewAlpha(r Rectangle) (out *Alpha) {
	return &Alpha{Pix: make([]uint8, pixelBufferLength(1, r, moxierun.Lit("Alpha"))), Stride: 1 * r.Dx(), Rect: r}
}

type Alpha16 struct {
	Pix    []uint8
	Stride int32
	Rect   Rectangle
}

func (p *Alpha16) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha16).ColorModel called on nil"))
	}
	return color.Alpha16Model()
}

func (p *Alpha16) Bounds() (out Rectangle) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha16).Bounds called on nil"))
	}
	return p.Rect
}

func (p *Alpha16) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha16).At called on nil"))
	}
	c := p.Alpha16At(x, y)
	_ = c
	return &c
}

func (p *Alpha16) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha16).RGBA64At called on nil"))
	}
	a := p.Alpha16At(x, y).A
	_ = a
	return color.RGBA64{a, a, a, a}
}

func (p *Alpha16) Alpha16At(x int32, y int32) (out color.Alpha16) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha16).Alpha16At called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.Alpha16{}
	}
	i := p.PixOffset(x, y)
	_ = i
	return color.Alpha16{uint16(p.Pix[i+0])<<8 | uint16(p.Pix[i+1])}
}

func (p *Alpha16) PixOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha16).PixOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.Stride + (x-p.Rect.Min.X)*2
}

func (p *Alpha16) Set(x int32, y int32, c color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha16).Set called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	c1 := color.Alpha16Model().Convert(c).(*color.Alpha16)
	_ = c1
	p.Pix[i+0] = uint8(c1.A >> 8)
	p.Pix[i+1] = uint8(c1.A)
}

func (p *Alpha16) SetRGBA64(x int32, y int32, c color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha16).SetRGBA64 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = uint8(c.A >> 8)
	p.Pix[i+1] = uint8(c.A)
}

func (p *Alpha16) SetAlpha16(x int32, y int32, c color.Alpha16) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha16).SetAlpha16 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = uint8(c.A >> 8)
	p.Pix[i+1] = uint8(c.A)
}

func (p *Alpha16) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha16).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &Alpha16{}
	}
	i := p.PixOffset(r.Min.X, r.Min.Y)
	_ = i
	return &Alpha16{Pix: moxierun.Reslice(p.Pix, int32(i), int32(len(p.Pix))), Stride: p.Stride, Rect: r}
}

func (p *Alpha16) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Alpha16).Opaque called on nil"))
	}
	if p.Rect.Empty() {
		return true
	}
	var (
		i0 int32 = int32(0)
		i1       = p.Rect.Dx() * 2
	)
	_ = i0
	_ = i1
	for y := p.Rect.Min.Y; y < p.Rect.Max.Y; y++ {
		for i := int32(i0); i < i1; i += 2 {
			if p.Pix[i+0] != 0xff || p.Pix[i+1] != 0xff {
				return false
			}
		}
		i0 += p.Stride
		i1 += p.Stride
	}
	return true
}

func NewAlpha16(r Rectangle) (out *Alpha16) {
	return &Alpha16{Pix: make([]uint8, pixelBufferLength(2, r, moxierun.Lit("Alpha16"))), Stride: 2 * r.Dx(), Rect: r}
}

type Gray struct {
	Pix    []uint8
	Stride int32
	Rect   Rectangle
}

func (p *Gray) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray).ColorModel called on nil"))
	}
	return color.GrayModel()
}

func (p *Gray) Bounds() (out Rectangle) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray).Bounds called on nil"))
	}
	return p.Rect
}

func (p *Gray) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray).At called on nil"))
	}
	c := p.GrayAt(x, y)
	_ = c
	return &c
}

func (p *Gray) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray).RGBA64At called on nil"))
	}
	gray := uint16(p.GrayAt(x, y).Y)
	_ = gray
	gray |= gray << 8
	return color.RGBA64{gray, gray, gray, 0xffff}
}

func (p *Gray) GrayAt(x int32, y int32) (out color.Gray) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray).GrayAt called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.Gray{}
	}
	i := p.PixOffset(x, y)
	_ = i
	return color.Gray{p.Pix[i]}
}

func (p *Gray) PixOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray).PixOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.Stride + (x-p.Rect.Min.X)*1
}

func (p *Gray) Set(x int32, y int32, c color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray).Set called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i] = color.GrayModel().Convert(c).(*color.Gray).Y
}

func (p *Gray) SetRGBA64(x int32, y int32, c color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray).SetRGBA64 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}

	gray := (19595*uint32(c.R) + 38470*uint32(c.G) + 7471*uint32(c.B) + 1<<15) >> 24
	_ = gray
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i] = uint8(gray)
}

func (p *Gray) SetGray(x int32, y int32, c color.Gray) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray).SetGray called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i] = c.Y
}

func (p *Gray) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &Gray{}
	}
	i := p.PixOffset(r.Min.X, r.Min.Y)
	_ = i
	return &Gray{Pix: moxierun.Reslice(p.Pix, int32(i), int32(len(p.Pix))), Stride: p.Stride, Rect: r}
}

func (p *Gray) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray).Opaque called on nil"))
	}
	return true
}

func NewGray(r Rectangle) (out *Gray) {
	return &Gray{Pix: make([]uint8, pixelBufferLength(1, r, moxierun.Lit("Gray"))), Stride: 1 * r.Dx(), Rect: r}
}

type Gray16 struct {
	Pix    []uint8
	Stride int32
	Rect   Rectangle
}

func (p *Gray16) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray16).ColorModel called on nil"))
	}
	return color.Gray16Model()
}

func (p *Gray16) Bounds() (out Rectangle) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray16).Bounds called on nil"))
	}
	return p.Rect
}

func (p *Gray16) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray16).At called on nil"))
	}
	c := p.Gray16At(x, y)
	_ = c
	return &c
}

func (p *Gray16) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray16).RGBA64At called on nil"))
	}
	gray := p.Gray16At(x, y).Y
	_ = gray
	return color.RGBA64{gray, gray, gray, 0xffff}
}

func (p *Gray16) Gray16At(x int32, y int32) (out color.Gray16) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray16).Gray16At called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.Gray16{}
	}
	i := p.PixOffset(x, y)
	_ = i
	return color.Gray16{uint16(p.Pix[i+0])<<8 | uint16(p.Pix[i+1])}
}

func (p *Gray16) PixOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray16).PixOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.Stride + (x-p.Rect.Min.X)*2
}

func (p *Gray16) Set(x int32, y int32, c color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray16).Set called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	c1 := color.Gray16Model().Convert(c).(*color.Gray16)
	_ = c1
	p.Pix[i+0] = uint8(c1.Y >> 8)
	p.Pix[i+1] = uint8(c1.Y)
}

func (p *Gray16) SetRGBA64(x int32, y int32, c color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray16).SetRGBA64 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}

	gray := (19595*uint32(c.R) + 38470*uint32(c.G) + 7471*uint32(c.B) + 1<<15) >> 16
	_ = gray
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = uint8(gray >> 8)
	p.Pix[i+1] = uint8(gray)
}

func (p *Gray16) SetGray16(x int32, y int32, c color.Gray16) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray16).SetGray16 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = uint8(c.Y >> 8)
	p.Pix[i+1] = uint8(c.Y)
}

func (p *Gray16) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray16).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &Gray16{}
	}
	i := p.PixOffset(r.Min.X, r.Min.Y)
	_ = i
	return &Gray16{Pix: moxierun.Reslice(p.Pix, int32(i), int32(len(p.Pix))), Stride: p.Stride, Rect: r}
}

func (p *Gray16) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Gray16).Opaque called on nil"))
	}
	return true
}

func NewGray16(r Rectangle) (out *Gray16) {
	return &Gray16{Pix: make([]uint8, pixelBufferLength(2, r, moxierun.Lit("Gray16"))), Stride: 2 * r.Dx(), Rect: r}
}

type CMYK struct {
	Pix    []uint8
	Stride int32
	Rect   Rectangle
}

func (p *CMYK) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*CMYK).ColorModel called on nil"))
	}
	return color.CMYKModel()
}

func (p *CMYK) Bounds() (out Rectangle) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*CMYK).Bounds called on nil"))
	}
	return p.Rect
}

func (p *CMYK) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*CMYK).At called on nil"))
	}
	c := p.CMYKAt(x, y)
	_ = c
	return &c
}

func (p *CMYK) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*CMYK).RGBA64At called on nil"))
	}
	r, g, b, a := func() (uint32, uint32, uint32, uint32) {
		__moxie_recv := p.CMYKAt(x, y)
		_ = __moxie_recv
		return __moxie_recv.RGBA()
	}()
	_ = r
	_ = g
	_ = b
	_ = a
	return color.RGBA64{uint16(r), uint16(g), uint16(b), uint16(a)}
}

func (p *CMYK) CMYKAt(x int32, y int32) (out color.CMYK) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*CMYK).CMYKAt called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.CMYK{}
	}
	i := p.PixOffset(x, y)
	_ = i
	return color.CMYK{p.Pix[i+0], p.Pix[i+1], p.Pix[i+2], p.Pix[i+3]}
}

func (p *CMYK) PixOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*CMYK).PixOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.Stride + (x-p.Rect.Min.X)*4
}

func (p *CMYK) Set(x int32, y int32, c color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*CMYK).Set called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	c1 := color.CMYKModel().Convert(c).(*color.CMYK)
	_ = c1
	p.Pix[i+0] = c1.C
	p.Pix[i+1] = c1.M
	p.Pix[i+2] = c1.Y
	p.Pix[i+3] = c1.K
}

func (p *CMYK) SetRGBA64(x int32, y int32, c color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*CMYK).SetRGBA64 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	cc, mm, yy, kk := color.RGBToCMYK(uint8(c.R>>8), uint8(c.G>>8), uint8(c.B>>8))
	_ = cc
	_ = mm
	_ = yy
	_ = kk
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = cc
	p.Pix[i+1] = mm
	p.Pix[i+2] = yy
	p.Pix[i+3] = kk
}

func (p *CMYK) SetCMYK(x int32, y int32, c color.CMYK) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*CMYK).SetCMYK called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i+0] = c.C
	p.Pix[i+1] = c.M
	p.Pix[i+2] = c.Y
	p.Pix[i+3] = c.K
}

func (p *CMYK) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*CMYK).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &CMYK{}
	}
	i := p.PixOffset(r.Min.X, r.Min.Y)
	_ = i
	return &CMYK{Pix: moxierun.Reslice(p.Pix, int32(i), int32(len(p.Pix))), Stride: p.Stride, Rect: r}
}

func (p *CMYK) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*CMYK).Opaque called on nil"))
	}
	return true
}

func NewCMYK(r Rectangle) (out *CMYK) {
	return &CMYK{Pix: make([]uint8, pixelBufferLength(4, r, moxierun.Lit("CMYK"))), Stride: 4 * r.Dx(), Rect: r}
}

type Palette []color.Color

func (p *Palette) Len() (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Palette).Len called on nil"))
	}
	return int32(len((*p)))
}

func (p *Palette) Index(c color.Color) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Palette).Index called on nil"))
	}
	return color.PaletteIndex((*p), c)
}

func (p *Palette) Convert(c color.Color) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Palette).Convert called on nil"))
	}
	return color.PaletteConvert((*p), c)
}

type Paletted struct {
	Pix     []uint8
	Stride  int32
	Rect    Rectangle
	Palette Palette
}

func (p *Paletted) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Paletted).ColorModel called on nil"))
	}
	return &p.Palette
}

func (p *Paletted) Bounds() (out Rectangle) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Paletted).Bounds called on nil"))
	}
	return p.Rect
}

func (p *Paletted) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Paletted).At called on nil"))
	}
	if int32(len(p.Palette)) == 0 {
		return nil
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return p.Palette[0]
	}
	i := p.PixOffset(x, y)
	_ = i
	return p.Palette[p.Pix[i]]
}

func (p *Paletted) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Paletted).RGBA64At called on nil"))
	}
	if int32(len(p.Palette)) == 0 {
		return color.RGBA64{}
	}
	c := color.Color(nil)
	_ = c
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		c = p.Palette[0]
	} else {
		i := p.PixOffset(x, y)
		_ = i
		c = p.Palette[p.Pix[i]]
	}
	r, g, b, a := c.RGBA()
	_ = r
	_ = g
	_ = b
	_ = a
	return color.RGBA64{uint16(r), uint16(g), uint16(b), uint16(a)}
}

func (p *Paletted) PixOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Paletted).PixOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.Stride + (x-p.Rect.Min.X)*1
}

func (p *Paletted) Set(x int32, y int32, c color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Paletted).Set called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i] = uint8(color.PaletteIndex(p.Palette, c))
}

func (p *Paletted) SetRGBA64(x int32, y int32, c color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Paletted).SetRGBA64 called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i] = uint8(color.PaletteIndex(p.Palette, &c))
}

func (p *Paletted) ColorIndexAt(x int32, y int32) (out uint8) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Paletted).ColorIndexAt called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return 0
	}
	i := p.PixOffset(x, y)
	_ = i
	return p.Pix[i]
}

func (p *Paletted) SetColorIndex(x int32, y int32, index uint8) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Paletted).SetColorIndex called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return
	}
	i := p.PixOffset(x, y)
	_ = i
	p.Pix[i] = index
}

func (p *Paletted) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Paletted).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &Paletted{Palette: p.Palette}
	}
	i := p.PixOffset(r.Min.X, r.Min.Y)
	_ = i
	return &Paletted{Pix: moxierun.Reslice(p.Pix, int32(i), int32(len(p.Pix))), Stride: p.Stride, Rect: p.Rect.Intersect(r), Palette: p.Palette}
}

func (p *Paletted) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Paletted).Opaque called on nil"))
	}
	present := make([]bool, 256)
	_ = present
	var (
		i0 int32 = int32(0)
		i1       = p.Rect.Dx()
	)
	_ = i0
	_ = i1
	for y := p.Rect.Min.Y; y < p.Rect.Max.Y; y++ {
		for _, c := range moxierun.Reslice(p.Pix, int32(i0), int32(i1)) {
			_ = c
			present[c] = true
		}
		i0 += p.Stride
		i1 += p.Stride
	}
	for __moxie_i, c := range p.Palette {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		if !present[i] {
			continue
		}
		_, _, _, a := c.RGBA()
		_ = a
		if a != 0xffff {
			return false
		}
	}
	return true
}

func NewPaletted(r Rectangle, p []color.Color) (out *Paletted) {
	return &Paletted{Pix: make([]uint8, pixelBufferLength(1, r, moxierun.Lit("Paletted"))), Stride: 1 * r.Dx(), Rect: r, Palette: Palette(p)}
}

//mxtogo:generated stringer
func (v Config) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v RGBA) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v RGBA64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v NRGBA) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v NRGBA64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Alpha) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Alpha16) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Gray) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Gray16) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CMYK) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Paletted) String() string {
	return string(moxierun.Render(v))
}
