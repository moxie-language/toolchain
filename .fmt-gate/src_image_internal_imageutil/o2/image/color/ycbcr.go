package color

import "moxieout/moxierun"

func RGBToYCbCr(r uint8, g uint8, b uint8) (yy uint8, cb uint8, cr uint8) {

	r1 := int32(r)
	_ = r1
	g1 := int32(g)
	_ = g1
	b1 := int32(b)
	_ = b1

	yyv := (19595*r1 + 38470*g1 + 7471*b1 + 1<<15) >> 16
	_ = yyv

	cbv := -11056*r1 - 21712*g1 + 32768*b1 + 257<<15
	_ = cbv
	if uint32(cbv)&0xff000000 == 0 {
		cbv >>= 16
	} else {
		cbv = ^(cbv >> 31)
	}

	crv := 32768*r1 - 27440*g1 - 5328*b1 + 257<<15
	_ = crv
	if uint32(crv)&0xff000000 == 0 {
		crv >>= 16
	} else {
		crv = ^(crv >> 31)
	}
	yy = uint8(yyv)
	cb = uint8(cbv)
	cr = uint8(crv)
	return yy, cb, cr
}

func YCbCrToRGB(y uint8, cb uint8, cr uint8) (rout uint8, gout uint8, bout uint8) {

	yy1 := int32(y) * 0x10101
	_ = yy1
	cb1 := int32(cb) - 128
	_ = cb1
	cr1 := int32(cr) - 128
	_ = cr1

	r := yy1 + 91881*cr1
	_ = r
	if uint32(r)&0xff000000 == 0 {
		r >>= 16
	} else {
		r = ^(r >> 31)
	}
	g := yy1 - 22554*cb1 - 46802*cr1
	_ = g
	if uint32(g)&0xff000000 == 0 {
		g >>= 16
	} else {
		g = ^(g >> 31)
	}
	b := yy1 + 116130*cb1
	_ = b
	if uint32(b)&0xff000000 == 0 {
		b >>= 16
	} else {
		b = ^(b >> 31)
	}
	return uint8(r), uint8(g), uint8(b)
}

type YCbCr struct {
	Y  uint8
	Cb uint8
	Cr uint8
}

func (c *YCbCr) RGBA() (rout uint32, gout uint32, bout uint32, aout uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*YCbCr).RGBA called on nil"))
	}

	yy1 := int32(c.Y) * 0x10101
	_ = yy1
	cb1 := int32(c.Cb) - 128
	_ = cb1
	cr1 := int32(c.Cr) - 128
	_ = cr1

	r := yy1 + 91881*cr1
	_ = r
	if uint32(r)&0xff000000 == 0 {
		r >>= 8
	} else {
		r = ^(r >> 31) & 0xffff
	}
	g := yy1 - 22554*cb1 - 46802*cr1
	_ = g
	if uint32(g)&0xff000000 == 0 {
		g >>= 8
	} else {
		g = ^(g >> 31) & 0xffff
	}
	b := yy1 + 116130*cb1
	_ = b
	if uint32(b)&0xff000000 == 0 {
		b >>= 8
	} else {
		b = ^(b >> 31) & 0xffff
	}
	return uint32(r), uint32(g), uint32(b), 0xffff
}

func YCbCrModel() (out Model) { return modelYCbCr }

func yCbCrModel(c Color) (out Color) {
	if _, ok := c.(*YCbCr); ok {
		return c
	}
	r, g, b, _ := c.RGBA()
	_ = r
	_ = g
	_ = b
	y, u, v := RGBToYCbCr(uint8(r>>8), uint8(g>>8), uint8(b>>8))
	_ = y
	_ = u
	_ = v
	return &YCbCr{y, u, v}
}

type NYCbCrA struct {
	YCbCr
	A uint8
}

func (c *NYCbCrA) RGBA() (rout uint32, gout uint32, bout uint32, aout uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*NYCbCrA).RGBA called on nil"))
	}

	yy1 := int32(c.Y) * 0x10101
	_ = yy1
	cb1 := int32(c.Cb) - 128
	_ = cb1
	cr1 := int32(c.Cr) - 128
	_ = cr1

	r := yy1 + 91881*cr1
	_ = r
	if uint32(r)&0xff000000 == 0 {
		r >>= 8
	} else {
		r = ^(r >> 31) & 0xffff
	}
	g := yy1 - 22554*cb1 - 46802*cr1
	_ = g
	if uint32(g)&0xff000000 == 0 {
		g >>= 8
	} else {
		g = ^(g >> 31) & 0xffff
	}
	b := yy1 + 116130*cb1
	_ = b
	if uint32(b)&0xff000000 == 0 {
		b >>= 8
	} else {
		b = ^(b >> 31) & 0xffff
	}

	a := uint32(c.A) * 0x101
	_ = a
	return uint32(r) * a / 0xffff, uint32(g) * a / 0xffff, uint32(b) * a / 0xffff, a
}

func NYCbCrAModel() (out Model) { return modelNYCbCrA }

func nYCbCrAModel(c Color) (out Color) {
	switch col := c.(type) {
	case *NYCbCrA:
		return col
	case *YCbCr:
		return &NYCbCrA{*col, 0xff}
	}
	r, g, b, a := c.RGBA()
	_ = r
	_ = g
	_ = b
	_ = a

	if a != 0 {
		r = (r * 0xffff) / a
		g = (g * 0xffff) / a
		b = (b * 0xffff) / a
	}
	y, u, v := RGBToYCbCr(uint8(r>>8), uint8(g>>8), uint8(b>>8))
	_ = y
	_ = u
	_ = v
	return &NYCbCrA{YCbCr{Y: y, Cb: u, Cr: v}, uint8(a >> 8)}
}

func RGBToCMYK(r uint8, g uint8, b uint8) (cout uint8, mout uint8, yout uint8, kout uint8) {
	rr := uint32(r)
	_ = rr
	gg := uint32(g)
	_ = gg
	bb := uint32(b)
	_ = bb
	w := rr
	_ = w
	if w < gg {
		w = gg
	}
	if w < bb {
		w = bb
	}
	if w == 0 {
		return 0, 0, 0, 0xff
	}
	c := (w - rr) * 0xff / w
	_ = c
	m := (w - gg) * 0xff / w
	_ = m
	y := (w - bb) * 0xff / w
	_ = y
	return uint8(c), uint8(m), uint8(y), uint8(0xff - w)
}

func CMYKToRGB(c uint8, m uint8, y uint8, k uint8) (rout uint8, gout uint8, bout uint8) {
	w := 0xffff - uint32(k)*0x101
	_ = w
	r := (0xffff - uint32(c)*0x101) * w / 0xffff
	_ = r
	g := (0xffff - uint32(m)*0x101) * w / 0xffff
	_ = g
	b := (0xffff - uint32(y)*0x101) * w / 0xffff
	_ = b
	return uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)
}

type CMYK struct {
	C uint8
	M uint8
	Y uint8
	K uint8
}

func (c *CMYK) RGBA() (rout uint32, gout uint32, bout uint32, aout uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: color.(*CMYK).RGBA called on nil"))
	}

	w := 0xffff - uint32(c.K)*0x101
	_ = w
	r := (0xffff - uint32(c.C)*0x101) * w / 0xffff
	_ = r
	g := (0xffff - uint32(c.M)*0x101) * w / 0xffff
	_ = g
	b := (0xffff - uint32(c.Y)*0x101) * w / 0xffff
	_ = b
	return r, g, b, 0xffff
}

func CMYKModel() (out Model) { return modelCMYK }

func cmykModel(c Color) (out Color) {
	if _, ok := c.(*CMYK); ok {
		return c
	}
	r, g, b, _ := c.RGBA()
	_ = r
	_ = g
	_ = b
	cc, mm, yy, kk := RGBToCMYK(uint8(r>>8), uint8(g>>8), uint8(b>>8))
	_ = cc
	_ = mm
	_ = yy
	_ = kk
	return &CMYK{cc, mm, yy, kk}
}
//mxtogo:generated stringer
func (v YCbCr) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v NYCbCrA) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v CMYK) String() string {
	return string(moxierun.Render(v))
}
