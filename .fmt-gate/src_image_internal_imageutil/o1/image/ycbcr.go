package image

import (
	"moxieout/image/color"
	"moxieout/moxierun"
)

type YCbCrSubsampleRatio int32

const (
	YCbCrSubsampleRatio444 YCbCrSubsampleRatio = 0
	YCbCrSubsampleRatio422                     = YCbCrSubsampleRatio(1)
	YCbCrSubsampleRatio420                     = YCbCrSubsampleRatio(2)
	YCbCrSubsampleRatio440                     = YCbCrSubsampleRatio(3)
	YCbCrSubsampleRatio411                     = YCbCrSubsampleRatio(4)
	YCbCrSubsampleRatio410                     = YCbCrSubsampleRatio(5)
)

func (s YCbCrSubsampleRatio) String() (out string) {
	switch s {
	case YCbCrSubsampleRatio444:
		return string(moxierun.Lit("YCbCrSubsampleRatio444"))
	case YCbCrSubsampleRatio422:
		return string(moxierun.Lit("YCbCrSubsampleRatio422"))
	case YCbCrSubsampleRatio420:
		return string(moxierun.Lit("YCbCrSubsampleRatio420"))
	case YCbCrSubsampleRatio440:
		return string(moxierun.Lit("YCbCrSubsampleRatio440"))
	case YCbCrSubsampleRatio411:
		return string(moxierun.Lit("YCbCrSubsampleRatio411"))
	case YCbCrSubsampleRatio410:
		return string(moxierun.Lit("YCbCrSubsampleRatio410"))
	}
	return string(moxierun.Lit("YCbCrSubsampleRatioUnknown"))
}

type YCbCr struct {
	Y              []uint8
	Cb             []uint8
	Cr             []uint8
	YStride        int32
	CStride        int32
	SubsampleRatio YCbCrSubsampleRatio
	Rect           Rectangle
}

func (p *YCbCr) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*YCbCr).ColorModel called on nil"))
	}
	return color.YCbCrModel()
}

func (p *YCbCr) Bounds() (out Rectangle) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*YCbCr).Bounds called on nil"))
	}
	return p.Rect
}

func (p *YCbCr) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*YCbCr).At called on nil"))
	}
	c := p.YCbCrAt(x, y)
	_ = c
	return &c
}

func (p *YCbCr) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*YCbCr).RGBA64At called on nil"))
	}
	r, g, b, a := func() (uint32, uint32, uint32, uint32) {
		__moxie_recv := p.YCbCrAt(x, y)
		_ = __moxie_recv
		return __moxie_recv.RGBA()
	}()
	_ = r
	_ = g
	_ = b
	_ = a
	return color.RGBA64{uint16(r), uint16(g), uint16(b), uint16(a)}
}

func (p *YCbCr) YCbCrAt(x int32, y int32) (out color.YCbCr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*YCbCr).YCbCrAt called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{x, y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.YCbCr{}
	}
	yi := p.YOffset(x, y)
	_ = yi
	ci := p.COffset(x, y)
	_ = ci
	return color.YCbCr{p.Y[yi], p.Cb[ci], p.Cr[ci]}
}

func (p *YCbCr) YOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*YCbCr).YOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.YStride + (x - p.Rect.Min.X)
}

func (p *YCbCr) COffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*YCbCr).COffset called on nil"))
	}
	switch p.SubsampleRatio {
	case YCbCrSubsampleRatio422:
		return (y-p.Rect.Min.Y)*p.CStride + (x/2 - p.Rect.Min.X/2)
	case YCbCrSubsampleRatio420:
		return (y/2-p.Rect.Min.Y/2)*p.CStride + (x/2 - p.Rect.Min.X/2)
	case YCbCrSubsampleRatio440:
		return (y/2-p.Rect.Min.Y/2)*p.CStride + (x - p.Rect.Min.X)
	case YCbCrSubsampleRatio411:
		return (y-p.Rect.Min.Y)*p.CStride + (x/4 - p.Rect.Min.X/4)
	case YCbCrSubsampleRatio410:
		return (y/2-p.Rect.Min.Y/2)*p.CStride + (x/4 - p.Rect.Min.X/4)
	}

	return (y-p.Rect.Min.Y)*p.CStride + (x - p.Rect.Min.X)
}

func (p *YCbCr) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*YCbCr).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &YCbCr{SubsampleRatio: p.SubsampleRatio}
	}
	yi := p.YOffset(r.Min.X, r.Min.Y)
	_ = yi
	ci := p.COffset(r.Min.X, r.Min.Y)
	_ = ci
	return &YCbCr{Y: moxierun.Reslice(p.Y, int32(yi), int32(len(p.Y))), Cb: moxierun.Reslice(p.Cb, int32(ci), int32(len(p.Cb))), Cr: moxierun.Reslice(p.Cr, int32(ci), int32(len(p.Cr))), SubsampleRatio: p.SubsampleRatio, YStride: p.YStride, CStride: p.CStride, Rect: r}
}

func (p *YCbCr) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*YCbCr).Opaque called on nil"))
	}
	return true
}

func yCbCrSize(r Rectangle, subsampleRatio YCbCrSubsampleRatio) (w int32, h int32, cw int32, ch int32) {
	w, h = r.Dx(), r.Dy()
	switch subsampleRatio {
	case YCbCrSubsampleRatio422:
		cw = (r.Max.X+1)/2 - r.Min.X/2
		ch = h
	case YCbCrSubsampleRatio420:
		cw = (r.Max.X+1)/2 - r.Min.X/2
		ch = (r.Max.Y+1)/2 - r.Min.Y/2
	case YCbCrSubsampleRatio440:
		cw = w
		ch = (r.Max.Y+1)/2 - r.Min.Y/2
	case YCbCrSubsampleRatio411:
		cw = (r.Max.X+3)/4 - r.Min.X/4
		ch = h
	case YCbCrSubsampleRatio410:
		cw = (r.Max.X+3)/4 - r.Min.X/4
		ch = (r.Max.Y+1)/2 - r.Min.Y/2
	default:

		cw = w
		ch = h
	}
	return w, h, cw, ch
}

func NewYCbCr(r Rectangle, subsampleRatio YCbCrSubsampleRatio) (out *YCbCr) {
	w, h, cw, ch := yCbCrSize(r, subsampleRatio)
	_ = w
	_ = h
	_ = cw
	_ = ch

	totalLength := add2NonNeg(mul3NonNeg(1, w, h), mul3NonNeg(2, cw, ch))
	_ = totalLength
	if totalLength < 0 {
		moxierun.Fatal(moxierun.Lit("image: NewYCbCr Rectangle has huge or negative dimensions"))
	}
	i0 := w*h + 0*cw*ch
	_ = i0
	i1 := w*h + 1*cw*ch
	_ = i1
	i2 := w*h + 2*cw*ch
	_ = i2
	b := make([]byte, i2)
	_ = b
	return &YCbCr{Y: moxierun.Reslice3(b, int32(0), int32(i0), int32(i0)), Cb: moxierun.Reslice3(b, int32(i0), int32(i1), int32(i1)), Cr: moxierun.Reslice3(b, int32(i1), int32(i2), int32(i2)), SubsampleRatio: subsampleRatio, YStride: w, CStride: cw, Rect: r}
}

type NYCbCrA struct {
	YCbCr
	A       []uint8
	AStride int32
}

func (p *NYCbCrA) ColorModel() (out color.Model) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NYCbCrA).ColorModel called on nil"))
	}
	return color.NYCbCrAModel()
}

func (p *NYCbCrA) At(x int32, y int32) (out color.Color) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NYCbCrA).At called on nil"))
	}
	c := p.NYCbCrAAt(x, y)
	_ = c
	return &c
}

func (p *NYCbCrA) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NYCbCrA).RGBA64At called on nil"))
	}
	r, g, b, a := func() (uint32, uint32, uint32, uint32) {
		__moxie_recv := p.NYCbCrAAt(x, y)
		_ = __moxie_recv
		return __moxie_recv.RGBA()
	}()
	_ = r
	_ = g
	_ = b
	_ = a
	return color.RGBA64{uint16(r), uint16(g), uint16(b), uint16(a)}
}

func (p *NYCbCrA) NYCbCrAAt(x int32, y int32) (out color.NYCbCrA) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NYCbCrA).NYCbCrAAt called on nil"))
	}
	if !(func() bool {
		__moxie_recv := Point{X: x, Y: y}
		_ = __moxie_recv
		return __moxie_recv.In(p.Rect)
	}()) {
		return color.NYCbCrA{}
	}
	yi := p.YOffset(x, y)
	_ = yi
	ci := p.COffset(x, y)
	_ = ci
	ai := p.AOffset(x, y)
	_ = ai
	return color.NYCbCrA{color.YCbCr{Y: p.Y[yi], Cb: p.Cb[ci], Cr: p.Cr[ci]}, p.A[ai]}
}

func (p *NYCbCrA) AOffset(x int32, y int32) (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NYCbCrA).AOffset called on nil"))
	}
	return (y-p.Rect.Min.Y)*p.AStride + (x - p.Rect.Min.X)
}

func (p *NYCbCrA) SubImage(r Rectangle) (out Image) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NYCbCrA).SubImage called on nil"))
	}
	r = r.Intersect(p.Rect)

	if r.Empty() {
		return &NYCbCrA{YCbCr: YCbCr{SubsampleRatio: p.SubsampleRatio}}
	}
	yi := p.YOffset(r.Min.X, r.Min.Y)
	_ = yi
	ci := p.COffset(r.Min.X, r.Min.Y)
	_ = ci
	ai := p.AOffset(r.Min.X, r.Min.Y)
	_ = ai
	return &NYCbCrA{YCbCr: YCbCr{Y: moxierun.Reslice(p.Y, int32(yi), int32(len(p.Y))), Cb: moxierun.Reslice(p.Cb, int32(ci), int32(len(p.Cb))), Cr: moxierun.Reslice(p.Cr, int32(ci), int32(len(p.Cr))), SubsampleRatio: p.SubsampleRatio, YStride: p.YStride, CStride: p.CStride, Rect: r}, A: moxierun.Reslice(p.A, int32(ai), int32(len(p.A))), AStride: p.AStride}
}

func (p *NYCbCrA) Opaque() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*NYCbCrA).Opaque called on nil"))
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
		for _, a := range moxierun.Reslice(p.A, int32(i0), int32(i1)) {
			_ = a
			if a != 0xff {
				return false
			}
		}
		i0 += p.AStride
		i1 += p.AStride
	}
	return true
}

func NewNYCbCrA(r Rectangle, subsampleRatio YCbCrSubsampleRatio) (out *NYCbCrA) {
	w, h, cw, ch := yCbCrSize(r, subsampleRatio)
	_ = w
	_ = h
	_ = cw
	_ = ch

	totalLength := add2NonNeg(mul3NonNeg(2, w, h), mul3NonNeg(2, cw, ch))
	_ = totalLength
	if totalLength < 0 {
		moxierun.Fatal(moxierun.Lit("image: NewNYCbCrA Rectangle has huge or negative dimension"))
	}
	i0 := 1*w*h + 0*cw*ch
	_ = i0
	i1 := 1*w*h + 1*cw*ch
	_ = i1
	i2 := 1*w*h + 2*cw*ch
	_ = i2
	i3 := 2*w*h + 2*cw*ch
	_ = i3
	b := make([]byte, i3)
	_ = b
	return &NYCbCrA{YCbCr: YCbCr{Y: moxierun.Reslice3(b, int32(0), int32(i0), int32(i0)), Cb: moxierun.Reslice3(b, int32(i0), int32(i1), int32(i1)), Cr: moxierun.Reslice3(b, int32(i1), int32(i2), int32(i2)), SubsampleRatio: subsampleRatio, YStride: w, CStride: cw, Rect: r}, A: moxierun.Reslice(b, int32(i2), int32(len(b))), AStride: w}
}

//mxtogo:generated stringer
func (v YCbCr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v NYCbCrA) String() string {
	return string(moxierun.Render(v))
}
