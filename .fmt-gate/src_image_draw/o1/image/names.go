package image

import (
	"moxieout/image/color"
	"moxieout/moxierun"
)

func Black() (out *Uniform) { return NewUniform(color.Black()) }

func White() (out *Uniform) { return NewUniform(color.White()) }

func Transparent() (out *Uniform) { return NewUniform(color.Transparent()) }

func Opaque() (out *Uniform) { return NewUniform(color.Opaque()) }

type Uniform struct {
	C color.Color
}

func (c *Uniform) RGBA() (r uint32, g uint32, b uint32, a uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Uniform).RGBA called on nil"))
	}
	return c.C.RGBA()
}

func (c *Uniform) ColorModel() (out color.Model) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Uniform).ColorModel called on nil"))
	}
	return c
}

func (c *Uniform) Convert(color.Color) (out color.Color) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Uniform).Convert called on nil"))
	}
	return c.C
}

func (c *Uniform) Bounds() (out Rectangle) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Uniform).Bounds called on nil"))
	}
	return Rectangle{Point{-1000000000, -1000000000}, Point{1000000000, 1000000000}}
}

func (c *Uniform) At(x int32, y int32) (out color.Color) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Uniform).At called on nil"))
	}
	return c.C
}

func (c *Uniform) RGBA64At(x int32, y int32) (out color.RGBA64) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Uniform).RGBA64At called on nil"))
	}
	r, g, b, a := c.C.RGBA()
	_ = r
	_ = g
	_ = b
	_ = a
	return color.RGBA64{uint16(r), uint16(g), uint16(b), uint16(a)}
}

func (c *Uniform) Opaque() (ok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Uniform).Opaque called on nil"))
	}
	_, _, _, a := c.C.RGBA()
	_ = a
	return a == 0xffff
}

func NewUniform(c color.Color) (out *Uniform) { return &Uniform{c} }

//mxtogo:generated stringer
func (v Uniform) String() string {
	return string(moxierun.Render(v))
}
