package color

import "moxieout/moxierun"

type Color interface {
	RGBA() (r uint32, g uint32, b uint32, a uint32)
}

type RGBA struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

func (c *RGBA) RGBA() (r uint32, g uint32, b uint32, a uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*RGBA).RGBA called on nil"))
	}
	r = uint32(c.R)
	r |= r << 8
	g = uint32(c.G)
	g |= g << 8
	b = uint32(c.B)
	b |= b << 8
	a = uint32(c.A)
	a |= a << 8
	return r, g, b, a
}

type RGBA64 struct {
	R uint16
	G uint16
	B uint16
	A uint16
}

func (c *RGBA64) RGBA() (r uint32, g uint32, b uint32, a uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*RGBA64).RGBA called on nil"))
	}
	return uint32(c.R), uint32(c.G), uint32(c.B), uint32(c.A)
}

type NRGBA struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

func (c *NRGBA) RGBA() (r uint32, g uint32, b uint32, a uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*NRGBA).RGBA called on nil"))
	}
	r = uint32(c.R)
	r |= r << 8
	r *= uint32(c.A)
	r /= 0xff
	g = uint32(c.G)
	g |= g << 8
	g *= uint32(c.A)
	g /= 0xff
	b = uint32(c.B)
	b |= b << 8
	b *= uint32(c.A)
	b /= 0xff
	a = uint32(c.A)
	a |= a << 8
	return r, g, b, a
}

type NRGBA64 struct {
	R uint16
	G uint16
	B uint16
	A uint16
}

func (c *NRGBA64) RGBA() (r uint32, g uint32, b uint32, a uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*NRGBA64).RGBA called on nil"))
	}
	r = uint32(c.R)
	r *= uint32(c.A)
	r /= 0xffff
	g = uint32(c.G)
	g *= uint32(c.A)
	g /= 0xffff
	b = uint32(c.B)
	b *= uint32(c.A)
	b /= 0xffff
	a = uint32(c.A)
	return r, g, b, a
}

type Alpha struct {
	A uint8
}

func (c *Alpha) RGBA() (r uint32, g uint32, b uint32, a uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*Alpha).RGBA called on nil"))
	}
	a = uint32(c.A)
	a |= a << 8
	return a, a, a, a
}

type Alpha16 struct {
	A uint16
}

func (c *Alpha16) RGBA() (r uint32, g uint32, b uint32, a uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*Alpha16).RGBA called on nil"))
	}
	a = uint32(c.A)
	return a, a, a, a
}

type Gray struct {
	Y uint8
}

func (c *Gray) RGBA() (r uint32, g uint32, b uint32, a uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*Gray).RGBA called on nil"))
	}
	y := uint32(c.Y)
	_ = y
	y |= y << 8
	return y, y, y, 0xffff
}

type Gray16 struct {
	Y uint16
}

func (c *Gray16) RGBA() (r uint32, g uint32, b uint32, a uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*Gray16).RGBA called on nil"))
	}
	y := uint32(c.Y)
	_ = y
	return y, y, y, 0xffff
}

type Model interface {
	Convert(c Color) Color
}

func ModelFunc(f func(Color) Color) (out Model) {

	return &modelFunc{f}
}

type modelFunc struct {
	f func(Color) Color
}

func (m *modelFunc) Convert(c Color) (out Color) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*modelFunc).Convert called on nil"))
	}
	return m.f(c)
}

var modelRgb Model

var modelRgb64 Model

var modelNrgba Model

var modelNrgba64 Model

var modelAlpha Model

var modelAlpha16 Model

var modelGray Model

var modelGray16 Model

var modelYCbCr Model

var modelNYCbCrA Model

var modelCMYK Model

func init() {
	modelRgb = ModelFunc(rgbaModel)
	modelRgb64 = ModelFunc(rgba64Model)
	modelNrgba = ModelFunc(nrgbaModel)
	modelNrgba64 = ModelFunc(nrgba64Model)
	modelAlpha = ModelFunc(alphaModel)
	modelAlpha16 = ModelFunc(alpha16Model)
	modelGray = ModelFunc(grayModel)
	modelGray16 = ModelFunc(gray16Model)
	modelYCbCr = ModelFunc(yCbCrModel)
	modelNYCbCrA = ModelFunc(nYCbCrAModel)
	modelCMYK = ModelFunc(cmykModel)
}

func RGBAModel() (out Model) { return modelRgb }

func RGBA64Model() (out Model) { return modelRgb64 }

func NRGBAModel() (out Model) { return modelNrgba }

func NRGBA64Model() (out Model) { return modelNrgba64 }

func AlphaModel() (out Model) { return modelAlpha }

func Alpha16Model() (out Model) { return modelAlpha16 }

func GrayModel() (out Model) { return modelGray }

func Gray16Model() (out Model) { return modelGray16 }

func rgbaModel(c Color) (out Color) {
	if _, ok := c.(*RGBA); ok {
		return c
	}
	r, g, b, a := c.RGBA()
	_ = r
	_ = g
	_ = b
	_ = a
	return &RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

func rgba64Model(c Color) (out Color) {
	if _, ok := c.(*RGBA64); ok {
		return c
	}
	r, g, b, a := c.RGBA()
	_ = r
	_ = g
	_ = b
	_ = a
	return &RGBA64{uint16(r), uint16(g), uint16(b), uint16(a)}
}

func nrgbaModel(c Color) (out Color) {
	if _, ok := c.(*NRGBA); ok {
		return c
	}
	r, g, b, a := c.RGBA()
	_ = r
	_ = g
	_ = b
	_ = a
	if a == 0xffff {
		return &NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), 0xff}
	}
	if a == 0 {
		return &NRGBA{0, 0, 0, 0}
	}

	r = (r * 0xffff) / a
	g = (g * 0xffff) / a
	b = (b * 0xffff) / a
	return &NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

func nrgba64Model(c Color) (out Color) {
	if _, ok := c.(*NRGBA64); ok {
		return c
	}
	r, g, b, a := c.RGBA()
	_ = r
	_ = g
	_ = b
	_ = a
	if a == 0xffff {
		return &NRGBA64{uint16(r), uint16(g), uint16(b), 0xffff}
	}
	if a == 0 {
		return &NRGBA64{0, 0, 0, 0}
	}

	r = (r * 0xffff) / a
	g = (g * 0xffff) / a
	b = (b * 0xffff) / a
	return &NRGBA64{uint16(r), uint16(g), uint16(b), uint16(a)}
}

func alphaModel(c Color) (out Color) {
	if _, ok := c.(*Alpha); ok {
		return c
	}
	_, _, _, a := c.RGBA()
	_ = a
	return &Alpha{uint8(a >> 8)}
}

func alpha16Model(c Color) (out Color) {
	if _, ok := c.(*Alpha16); ok {
		return c
	}
	_, _, _, a := c.RGBA()
	_ = a
	return &Alpha16{uint16(a)}
}

func grayModel(c Color) (out Color) {
	if _, ok := c.(*Gray); ok {
		return c
	}
	r, g, b, _ := c.RGBA()
	_ = r
	_ = g
	_ = b

	y := (19595*r + 38470*g + 7471*b + 1<<15) >> 24
	_ = y
	return &Gray{uint8(y)}
}

func gray16Model(c Color) (out Color) {
	if _, ok := c.(*Gray16); ok {
		return c
	}
	r, g, b, _ := c.RGBA()
	_ = r
	_ = g
	_ = b

	y := (19595*r + 38470*g + 7471*b + 1<<15) >> 16
	_ = y
	return &Gray16{uint16(y)}
}

func PaletteConvert(p []Color, c Color) (out Color) {
	if int32(len(p)) == 0 {
		return nil
	}
	return p[PaletteIndex(p, c)]
}

func PaletteIndex(p []Color, c Color) (ret int32) {

	cr, cg, cb, ca := c.RGBA()
	_ = cr
	_ = cg
	_ = cb
	_ = ca
	ret, bestSum := 0, uint32(1<<32-1)
	_ = ret
	_ = bestSum
	for __moxie_i, v := range p {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		vr, vg, vb, va := v.RGBA()
		_ = vr
		_ = vg
		_ = vb
		_ = va
		sum := sqDiff(cr, vr) + sqDiff(cg, vg) + sqDiff(cb, vb) + sqDiff(ca, va)
		_ = sum
		if sum < bestSum {
			if sum == 0 {
				return i
			}
			ret, bestSum = i, sum
		}
	}
	return ret
}

func sqDiff(x uint32, y uint32) (out uint32) {

	d := x - y
	_ = d
	return (d * d) >> 2
}

func Black() (out *Gray16) { return &Gray16{0} }

func White() (out *Gray16) { return &Gray16{0xffff} }

func Transparent() (out *Alpha16) { return &Alpha16{0} }

func Opaque() (out *Alpha16) { return &Alpha16{0xffff} }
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
func (v modelFunc) String() string {
	return string(moxierun.Render(v))
}
