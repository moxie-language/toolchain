package draw

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"

	"moxieout/image"
	"moxieout/image/color"
	"moxieout/image/internal/imageutil"
)

var maxChannel uint32 = 1<<16 - 1

type Image interface {
	image.Image
	Set(x int32, y int32, c color.Color)
}

type RGBA64Image interface {
	image.RGBA64Image
	Set(x int32, y int32, c color.Color)
	SetRGBA64(x int32, y int32, c color.RGBA64)
}

type Quantizer interface {
	Quantize(p []color.Color, m image.Image) []color.Color
}

type Op int32

const (
	Over Op = 0

	Src = Op(1)
)

func (op Op) Draw(dst Image, r image.Rectangle, src image.Image, sp image.Point) {
	DrawMask(dst, r, src, sp, nil, image.Point{}, op)
}

type Drawer interface {
	Draw(dst Image, r image.Rectangle, src image.Image, sp image.Point)
}

func FloydSteinberg() (out Drawer) { return &floydSteinberg{} }

type floydSteinberg struct {
}

func (fs floydSteinberg) Draw(dst Image, r image.Rectangle, src image.Image, sp image.Point) {
	clip(dst, &r, src, &sp, nil, nil)
	if r.Empty() {
		return
	}
	drawPaletted(dst, r, src, sp, true)
}

func clip(dst Image, r *image.Rectangle, src image.Image, sp *image.Point, mask image.Image, mp *image.Point) {
	orig := r.Min
	_ = orig
	*r = r.Intersect(dst.Bounds())
	*r = r.Intersect(func() image.Rectangle {
		__moxie_recv := src.Bounds()
		_ = __moxie_recv
		return __moxie_recv.Add(orig.Sub(*sp))
	}())
	if mask != nil {
		*r = r.Intersect(func() image.Rectangle {
			__moxie_recv := mask.Bounds()
			_ = __moxie_recv
			return __moxie_recv.Add(orig.Sub(*mp))
		}())
	}
	dx := r.Min.X - orig.X
	_ = dx
	dy := r.Min.Y - orig.Y
	_ = dy
	if dx == 0 && dy == 0 {
		return
	}
	sp.X += dx
	sp.Y += dy
	if mp != nil {
		mp.X += dx
		mp.Y += dy
	}
}

func processBackward(dst image.Image, r image.Rectangle, src image.Image, sp image.Point) (out bool) {
	return dst == src && r.Overlaps(r.Add(sp.Sub(r.Min))) && (sp.Y < r.Min.Y || (sp.Y == r.Min.Y && sp.X < r.Min.X))
}

func Draw(dst Image, r image.Rectangle, src image.Image, sp image.Point, op Op) {
	DrawMask(dst, r, src, sp, nil, image.Point{}, op)
}

func DrawMask(dst Image, r image.Rectangle, src image.Image, sp image.Point, mask image.Image, mp image.Point, op Op) {
	clip(dst, &r, src, &sp, mask, &mp)
	if r.Empty() {
		return
	}

	switch dst0 := dst.(type) {
	case *image.RGBA:
		if op == Over {
			if mask == nil {
				switch src0 := src.(type) {
				case *image.Uniform:
					sr, sg, sb, sa := src0.RGBA()
					if sa == 0xffff {
						drawFillSrc(dst0, r, sr, sg, sb, sa)
					} else {
						drawFillOver(dst0, r, sr, sg, sb, sa)
					}
					return
				case *image.RGBA:
					drawCopyOver(dst0, r, src0, sp)
					return
				case *image.NRGBA:
					drawNRGBAOver(dst0, r, src0, sp)
					return
				case *image.YCbCr:

					if imageutil.DrawYCbCr(dst0, r, src0, sp) {
						return
					}
				case *image.Gray:
					drawGray(dst0, r, src0, sp)
					return
				case *image.CMYK:
					drawCMYK(dst0, r, src0, sp)
					return
				}
			} else if mask0, ok := mask.(*image.Alpha); ok {
				switch src0 := src.(type) {
				case *image.Uniform:
					drawGlyphOver(dst0, r, src0, mask0, mp)
					return
				case *image.RGBA:
					drawRGBAMaskOver(dst0, r, src0, sp, mask0, mp)
					return
				case *image.Gray:
					drawGrayMaskOver(dst0, r, src0, sp, mask0, mp)
					return

				case image.RGBA64Image:
					drawRGBA64ImageMaskOver(dst0, r, src0, sp, mask0, mp)
					return
				}
			}
		} else {
			if mask == nil {
				switch src0 := src.(type) {
				case *image.Uniform:
					sr, sg, sb, sa := src0.RGBA()
					drawFillSrc(dst0, r, sr, sg, sb, sa)
					return
				case *image.RGBA:
					d0 := dst0.PixOffset(r.Min.X, r.Min.Y)
					s0 := src0.PixOffset(sp.X, sp.Y)
					drawCopySrc(moxierun.Reslice(dst0.Pix, int32(d0), int32(len(dst0.Pix))), dst0.Stride, r, moxierun.Reslice(src0.Pix, int32(s0), int32(len(src0.Pix))), src0.Stride, sp, 4*r.Dx())
					return
				case *image.NRGBA:
					drawNRGBASrc(dst0, r, src0, sp)
					return
				case *image.YCbCr:
					if imageutil.DrawYCbCr(dst0, r, src0, sp) {
						return
					}
				case *image.Gray:
					drawGray(dst0, r, src0, sp)
					return
				case *image.CMYK:
					drawCMYK(dst0, r, src0, sp)
					return
				}
			}
		}
		drawRGBA(dst0, r, src, sp, mask, mp, op)
		return
	case *image.Paletted:
		if op == Src && mask == nil {
			if src0, ok := src.(*image.Uniform); ok {
				colorIndex := uint8(color.PaletteIndex(dst0.Palette, src0.C))
				_ = colorIndex
				i0 := dst0.PixOffset(r.Min.X, r.Min.Y)
				_ = i0
				i1 := i0 + r.Dx()
				_ = i1
				for i := i0; i < i1; i++ {
					dst0.Pix[i] = colorIndex
				}
				firstRow := moxierun.Reslice(dst0.Pix, int32(i0), int32(i1))
				_ = firstRow
				for y := r.Min.Y + 1; y < r.Max.Y; y++ {
					i0 += dst0.Stride
					i1 += dst0.Stride
					mxutil.CopyRange(dst0.Pix, i0, firstRow, 0, i1-i0)
				}
				return
			} else if !processBackward(dst, r, src, sp) {
				drawPaletted(dst0, r, src, sp, false)
				return
			}
		}
	case *image.NRGBA:
		if op == Src && mask == nil {
			if src0, ok := src.(*image.NRGBA); ok {
				d0 := dst0.PixOffset(r.Min.X, r.Min.Y)
				_ = d0
				s0 := src0.PixOffset(sp.X, sp.Y)
				_ = s0
				drawCopySrc(moxierun.Reslice(dst0.Pix, int32(d0), int32(len(dst0.Pix))), dst0.Stride, r, moxierun.Reslice(src0.Pix, int32(s0), int32(len(src0.Pix))), src0.Stride, sp, 4*r.Dx())
				return
			}
		}
	case *image.NRGBA64:
		if op == Src && mask == nil {
			if src0, ok := src.(*image.NRGBA64); ok {
				d0 := dst0.PixOffset(r.Min.X, r.Min.Y)
				_ = d0
				s0 := src0.PixOffset(sp.X, sp.Y)
				_ = s0
				drawCopySrc(moxierun.Reslice(dst0.Pix, int32(d0), int32(len(dst0.Pix))), dst0.Stride, r, moxierun.Reslice(src0.Pix, int32(s0), int32(len(src0.Pix))), src0.Stride, sp, 8*r.Dx())
				return
			}
		}
	}
	var (
		x0       = r.Min.X
		x1       = r.Max.X
		dx int32 = int32(1)
	)
	_ = x0
	_ = x1
	_ = dx
	var (
		y0       = r.Min.Y
		y1       = r.Max.Y
		dy int32 = int32(1)
	)
	_ = y0
	_ = y1
	_ = dy
	if processBackward(dst, r, src, sp) {
		x0, x1, dx = x1-1, x0-1, -1
		y0, y1, dy = y1-1, y0-1, -1
	}

	if dst0, okta := dst.(RGBA64Image); okta && (dst0 != nil) {
		if src0, oktb := src.(image.RGBA64Image); oktb && (src0 != nil) {
			if mask == nil {
				sy1 := sp.Y + y0 - r.Min.Y
				_ = sy1
				my1 := mp.Y + y0 - r.Min.Y
				_ = my1
				for y := y0; y != y1; y, sy1, my1 = y+dy, sy1+dy, my1+dy {
					sx := sp.X + x0 - r.Min.X
					_ = sx
					mx := mp.X + x0 - r.Min.X
					_ = mx
					for x := x0; x != x1; x, sx, mx = x+dx, sx+dx, mx+dx {
						if op == Src {
							dst0.SetRGBA64(x, y, src0.RGBA64At(sx, sy1))
						} else {
							srgba := src0.RGBA64At(sx, sy1)
							_ = srgba
							a := maxChannel - uint32(srgba.A)
							_ = a
							drgba := dst0.RGBA64At(x, y)
							_ = drgba
							dst0.SetRGBA64(x, y, color.RGBA64{R: uint16((uint32(drgba.R)*a)/maxChannel) + srgba.R, G: uint16((uint32(drgba.G)*a)/maxChannel) + srgba.G, B: uint16((uint32(drgba.B)*a)/maxChannel) + srgba.B, A: uint16((uint32(drgba.A)*a)/maxChannel) + srgba.A})
						}
					}
				}
				return
			} else if mask0, oktc := mask.(image.RGBA64Image); oktc && mask0 != nil {
				sy2 := sp.Y + y0 - r.Min.Y
				_ = sy2
				my2 := mp.Y + y0 - r.Min.Y
				_ = my2
				for y := y0; y != y1; y, sy2, my2 = y+dy, sy2+dy, my2+dy {
					sx := sp.X + x0 - r.Min.X
					_ = sx
					mx := mp.X + x0 - r.Min.X
					_ = mx
					for x := x0; x != x1; x, sx, mx = x+dx, sx+dx, mx+dx {
						ma := uint32(mask0.RGBA64At(mx, my2).A)
						_ = ma
						switch {
						case ma == 0:
							if op == Over {

							} else {
								dst0.SetRGBA64(x, y, color.RGBA64{})
							}
						case ma == maxChannel && op == Src:
							dst0.SetRGBA64(x, y, src0.RGBA64At(sx, sy2))
						default:
							srgba := src0.RGBA64At(sx, sy2)
							if op == Over {
								drgba := dst0.RGBA64At(x, y)
								_ = drgba
								a := maxChannel - (uint32(srgba.A) * ma / maxChannel)
								_ = a
								dst0.SetRGBA64(x, y, color.RGBA64{R: uint16((uint32(drgba.R)*a + uint32(srgba.R)*ma) / maxChannel), G: uint16((uint32(drgba.G)*a + uint32(srgba.G)*ma) / maxChannel), B: uint16((uint32(drgba.B)*a + uint32(srgba.B)*ma) / maxChannel), A: uint16((uint32(drgba.A)*a + uint32(srgba.A)*ma) / maxChannel)})
							} else {
								dst0.SetRGBA64(x, y, color.RGBA64{R: uint16(uint32(srgba.R) * ma / maxChannel), G: uint16(uint32(srgba.G) * ma / maxChannel), B: uint16(uint32(srgba.B) * ma / maxChannel), A: uint16(uint32(srgba.A) * ma / maxChannel)})
							}
						}
					}
				}
				return
			}
		}
	}

	var out color.RGBA64
	_ = out
	fsy := sp.Y + y0 - r.Min.Y
	_ = fsy
	fmy := mp.Y + y0 - r.Min.Y
	_ = fmy
	for y := y0; y != y1; y, fsy, fmy = y+dy, fsy+dy, fmy+dy {
		sx := sp.X + x0 - r.Min.X
		_ = sx
		mx := mp.X + x0 - r.Min.X
		_ = mx
		for x := x0; x != x1; x, sx, mx = x+dx, sx+dx, mx+dx {
			ma := uint32(maxChannel)
			_ = ma
			if mask != nil {
				_, _, _, ma = mask.At(mx, fmy).RGBA()
			}
			switch {
			case ma == 0:
				if op == Over {

				} else {
					dst.Set(x, y, color.Transparent())
				}
			case ma == maxChannel && op == Src:
				dst.Set(x, y, src.At(sx, fsy))
			default:
				sr, sg, sb, sa := src.At(sx, fsy).RGBA()
				if op == Over {
					dr, dg, db, da := dst.At(x, y).RGBA()
					_ = dr
					_ = dg
					_ = db
					_ = da
					a := maxChannel - (sa * ma / maxChannel)
					_ = a
					out.R = uint16((dr*a + sr*ma) / maxChannel)
					out.G = uint16((dg*a + sg*ma) / maxChannel)
					out.B = uint16((db*a + sb*ma) / maxChannel)
					out.A = uint16((da*a + sa*ma) / maxChannel)
				} else {
					out.R = uint16(sr * ma / maxChannel)
					out.G = uint16(sg * ma / maxChannel)
					out.B = uint16(sb * ma / maxChannel)
					out.A = uint16(sa * ma / maxChannel)
				}

				dst.Set(x, y, &out)
			}
		}
	}
}

func drawFillOver(dst *image.RGBA, r image.Rectangle, sr uint32, sg uint32, sb uint32, sa uint32) {

	a := (maxChannel - sa) * 0x101
	_ = a
	i0 := dst.PixOffset(r.Min.X, r.Min.Y)
	_ = i0
	i1 := i0 + r.Dx()*4
	_ = i1
	for y := r.Min.Y; y != r.Max.Y; y++ {
		for i := i0; i < i1; i += 4 {
			dr := &dst.Pix[i+0]
			_ = dr
			dg := &dst.Pix[i+1]
			_ = dg
			db := &dst.Pix[i+2]
			_ = db
			da := &dst.Pix[i+3]
			_ = da
			*dr = uint8((uint32(*dr)*a/maxChannel + sr) >> 8)
			*dg = uint8((uint32(*dg)*a/maxChannel + sg) >> 8)
			*db = uint8((uint32(*db)*a/maxChannel + sb) >> 8)
			*da = uint8((uint32(*da)*a/maxChannel + sa) >> 8)
		}
		i0 += dst.Stride
		i1 += dst.Stride
	}
}

func drawFillSrc(dst *image.RGBA, r image.Rectangle, sr uint32, sg uint32, sb uint32, sa uint32) {
	sr8 := uint8(sr >> 8)
	_ = sr8
	sg8 := uint8(sg >> 8)
	_ = sg8
	sb8 := uint8(sb >> 8)
	_ = sb8
	sa8 := uint8(sa >> 8)
	_ = sa8

	i0 := dst.PixOffset(r.Min.X, r.Min.Y)
	_ = i0
	i1 := i0 + r.Dx()*4
	_ = i1
	for i := i0; i < i1; i += 4 {
		dst.Pix[i+0] = sr8
		dst.Pix[i+1] = sg8
		dst.Pix[i+2] = sb8
		dst.Pix[i+3] = sa8
	}
	firstRow := moxierun.Reslice(dst.Pix, int32(i0), int32(i1))
	_ = firstRow
	for y := r.Min.Y + 1; y < r.Max.Y; y++ {
		i0 += dst.Stride
		i1 += dst.Stride
		mxutil.CopyRange(dst.Pix, i0, firstRow, 0, i1-i0)
	}
}

func drawCopyOver(dst *image.RGBA, r image.Rectangle, src *image.RGBA, sp image.Point) {
	dx, dy := r.Dx(), r.Dy()
	_ = dx
	_ = dy
	d0 := dst.PixOffset(r.Min.X, r.Min.Y)
	_ = d0
	s0 := src.PixOffset(sp.X, sp.Y)
	_ = s0
	var (
		ddelta, sdelta int32
		i0, i1, idelta int32
	)
	_ = ddelta
	_ = sdelta
	_ = i0
	_ = i1
	_ = idelta

	if r.Min.Y < sp.Y || r.Min.Y == sp.Y && r.Min.X <= sp.X {
		ddelta = dst.Stride
		sdelta = src.Stride
		i0, i1, idelta = 0, dx*4, +4
	} else {

		d0 += (dy - 1) * dst.Stride
		s0 += (dy - 1) * src.Stride
		ddelta = -dst.Stride
		sdelta = -src.Stride
		i0, i1, idelta = (dx-1)*4, -4, -4
	}
	for ; dy > 0; dy-- {
		drow := d0
		_ = drow
		spix := moxierun.Reslice(src.Pix, int32(s0), int32(len(src.Pix)))
		_ = spix
		for i := i0; i != i1; i += idelta {
			s := moxierun.Reslice3(spix, int32(i), int32(i+4), int32(i+4))
			_ = s
			sr := uint32(s[0]) * 0x101
			_ = sr
			sg := uint32(s[1]) * 0x101
			_ = sg
			sb := uint32(s[2]) * 0x101
			_ = sb
			sa := uint32(s[3]) * 0x101
			_ = sa

			a := (maxChannel - sa) * 0x101
			_ = a
			dst.Pix[drow+i+0] = uint8((uint32(dst.Pix[drow+i+0])*a/maxChannel + sr) >> 8)
			dst.Pix[drow+i+1] = uint8((uint32(dst.Pix[drow+i+1])*a/maxChannel + sg) >> 8)
			dst.Pix[drow+i+2] = uint8((uint32(dst.Pix[drow+i+2])*a/maxChannel + sb) >> 8)
			dst.Pix[drow+i+3] = uint8((uint32(dst.Pix[drow+i+3])*a/maxChannel + sa) >> 8)
		}
		d0 += ddelta
		s0 += sdelta
	}
}

func drawCopySrc(dstPix []byte, dstStride int32, r image.Rectangle, srcPix []byte, srcStride int32, sp image.Point, bytesPerRow int32) {
	var (
		d0     int32 = int32(0)
		s0     int32 = int32(0)
		ddelta       = dstStride
		sdelta       = srcStride
		dy           = r.Dy()
	)
	_ = d0
	_ = s0
	_ = ddelta
	_ = sdelta
	_ = dy
	if r.Min.Y > sp.Y {

		d0 = (dy - 1) * dstStride
		s0 = (dy - 1) * srcStride
		ddelta = -dstStride
		sdelta = -srcStride
	}
	for ; dy > 0; dy-- {
		mxutil.CopyRange(dstPix, d0, srcPix, s0, bytesPerRow)
		d0 += ddelta
		s0 += sdelta
	}
}

func drawNRGBAOver(dst *image.RGBA, r image.Rectangle, src *image.NRGBA, sp image.Point) {
	i0 := (r.Min.X - dst.Rect.Min.X) * 4
	_ = i0
	i1 := (r.Max.X - dst.Rect.Min.X) * 4
	_ = i1
	si0 := (sp.X - src.Rect.Min.X) * 4
	_ = si0
	yMax := r.Max.Y - dst.Rect.Min.Y
	_ = yMax
	y := r.Min.Y - dst.Rect.Min.Y
	_ = y
	sy := sp.Y - src.Rect.Min.Y
	_ = sy
	for ; y != yMax; y, sy = y+1, sy+1 {
		drow := y * dst.Stride
		_ = drow
		spix := moxierun.Reslice(src.Pix, int32(sy*src.Stride), int32(len(src.Pix)))
		_ = spix
		for i, si := i0, si0; i < i1; i, si = i+4, si+4 {

			s := moxierun.Reslice3(spix, int32(si), int32(si+4), int32(si+4))
			_ = s
			sa := uint32(s[3]) * 0x101
			_ = sa
			sr := uint32(s[0]) * sa / 0xff
			_ = sr
			sg := uint32(s[1]) * sa / 0xff
			_ = sg
			sb := uint32(s[2]) * sa / 0xff
			_ = sb
			dr := uint32(dst.Pix[drow+i+0])
			_ = dr
			dg := uint32(dst.Pix[drow+i+1])
			_ = dg
			db := uint32(dst.Pix[drow+i+2])
			_ = db
			da := uint32(dst.Pix[drow+i+3])
			_ = da

			a := (maxChannel - sa) * 0x101
			_ = a
			dst.Pix[drow+i+0] = uint8((dr*a/maxChannel + sr) >> 8)
			dst.Pix[drow+i+1] = uint8((dg*a/maxChannel + sg) >> 8)
			dst.Pix[drow+i+2] = uint8((db*a/maxChannel + sb) >> 8)
			dst.Pix[drow+i+3] = uint8((da*a/maxChannel + sa) >> 8)
		}
	}
}

func drawNRGBASrc(dst *image.RGBA, r image.Rectangle, src *image.NRGBA, sp image.Point) {
	i0 := (r.Min.X - dst.Rect.Min.X) * 4
	_ = i0
	i1 := (r.Max.X - dst.Rect.Min.X) * 4
	_ = i1
	si0 := (sp.X - src.Rect.Min.X) * 4
	_ = si0
	yMax := r.Max.Y - dst.Rect.Min.Y
	_ = yMax
	y := r.Min.Y - dst.Rect.Min.Y
	_ = y
	sy := sp.Y - src.Rect.Min.Y
	_ = sy
	for ; y != yMax; y, sy = y+1, sy+1 {
		drow := y * dst.Stride
		_ = drow
		spix := moxierun.Reslice(src.Pix, int32(sy*src.Stride), int32(len(src.Pix)))
		_ = spix
		for i, si := i0, si0; i < i1; i, si = i+4, si+4 {

			s := moxierun.Reslice3(spix, int32(si), int32(si+4), int32(si+4))
			_ = s
			sa := uint32(s[3]) * 0x101
			_ = sa
			sr := uint32(s[0]) * sa / 0xff
			_ = sr
			sg := uint32(s[1]) * sa / 0xff
			_ = sg
			sb := uint32(s[2]) * sa / 0xff
			_ = sb
			dst.Pix[drow+i+0] = uint8(sr >> 8)
			dst.Pix[drow+i+1] = uint8(sg >> 8)
			dst.Pix[drow+i+2] = uint8(sb >> 8)
			dst.Pix[drow+i+3] = uint8(sa >> 8)
		}
	}
}

func drawGray(dst *image.RGBA, r image.Rectangle, src *image.Gray, sp image.Point) {
	i0 := (r.Min.X - dst.Rect.Min.X) * 4
	_ = i0
	i1 := (r.Max.X - dst.Rect.Min.X) * 4
	_ = i1
	si0 := (sp.X - src.Rect.Min.X) * 1
	_ = si0
	yMax := r.Max.Y - dst.Rect.Min.Y
	_ = yMax
	y := r.Min.Y - dst.Rect.Min.Y
	_ = y
	sy := sp.Y - src.Rect.Min.Y
	_ = sy
	for ; y != yMax; y, sy = y+1, sy+1 {
		drow := y * dst.Stride
		_ = drow
		spix := moxierun.Reslice(src.Pix, int32(sy*src.Stride), int32(len(src.Pix)))
		_ = spix
		for i, si := i0, si0; i < i1; i, si = i+4, si+1 {
			p := spix[si]
			_ = p
			dst.Pix[drow+i+0] = p
			dst.Pix[drow+i+1] = p
			dst.Pix[drow+i+2] = p
			dst.Pix[drow+i+3] = 255
		}
	}
}

func drawCMYK(dst *image.RGBA, r image.Rectangle, src *image.CMYK, sp image.Point) {
	i0 := (r.Min.X - dst.Rect.Min.X) * 4
	_ = i0
	i1 := (r.Max.X - dst.Rect.Min.X) * 4
	_ = i1
	si0 := (sp.X - src.Rect.Min.X) * 4
	_ = si0
	yMax := r.Max.Y - dst.Rect.Min.Y
	_ = yMax
	y := r.Min.Y - dst.Rect.Min.Y
	_ = y
	sy := sp.Y - src.Rect.Min.Y
	_ = sy
	for ; y != yMax; y, sy = y+1, sy+1 {
		drow := y * dst.Stride
		_ = drow
		spix := moxierun.Reslice(src.Pix, int32(sy*src.Stride), int32(len(src.Pix)))
		_ = spix
		for i, si := i0, si0; i < i1; i, si = i+4, si+4 {
			s := moxierun.Reslice3(spix, int32(si), int32(si+4), int32(si+4))
			_ = s
			dst.Pix[drow+i+0], dst.Pix[drow+i+1], dst.Pix[drow+i+2] = color.CMYKToRGB(s[0], s[1], s[2], s[3])
			dst.Pix[drow+i+3] = 255
		}
	}
}

func drawGlyphOver(dst *image.RGBA, r image.Rectangle, src *image.Uniform, mask *image.Alpha, mp image.Point) {
	i0 := dst.PixOffset(r.Min.X, r.Min.Y)
	_ = i0
	i1 := i0 + r.Dx()*4
	_ = i1
	mi0 := mask.PixOffset(mp.X, mp.Y)
	_ = mi0
	sr, sg, sb, sa := src.RGBA()
	_ = sr
	_ = sg
	_ = sb
	_ = sa
	for y, my := r.Min.Y, mp.Y; y != r.Max.Y; y, my = y+1, my+1 {
		for i, mi := i0, mi0; i < i1; i, mi = i+4, mi+1 {
			ma := uint32(mask.Pix[mi])
			_ = ma
			if ma == 0 {
				continue
			}
			ma |= ma << 8

			a := (maxChannel - (sa * ma / maxChannel)) * 0x101
			_ = a
			dst.Pix[i+0] = uint8((uint32(dst.Pix[i+0])*a + sr*ma) / maxChannel >> 8)
			dst.Pix[i+1] = uint8((uint32(dst.Pix[i+1])*a + sg*ma) / maxChannel >> 8)
			dst.Pix[i+2] = uint8((uint32(dst.Pix[i+2])*a + sb*ma) / maxChannel >> 8)
			dst.Pix[i+3] = uint8((uint32(dst.Pix[i+3])*a + sa*ma) / maxChannel >> 8)
		}
		i0 += dst.Stride
		i1 += dst.Stride
		mi0 += mask.Stride
	}
}

func drawGrayMaskOver(dst *image.RGBA, r image.Rectangle, src *image.Gray, sp image.Point, mask *image.Alpha, mp image.Point) {
	var (
		x0       = r.Min.X
		x1       = r.Max.X
		dx int32 = int32(1)
	)
	_ = x0
	_ = x1
	_ = dx
	var (
		y0       = r.Min.Y
		y1       = r.Max.Y
		dy int32 = int32(1)
	)
	_ = y0
	_ = y1
	_ = dy
	if r.Overlaps(r.Add(sp.Sub(r.Min))) {
		if sp.Y < r.Min.Y || sp.Y == r.Min.Y && sp.X < r.Min.X {
			x0, x1, dx = x1-1, x0-1, -1
			y0, y1, dy = y1-1, y0-1, -1
		}
	}
	sy := sp.Y + y0 - r.Min.Y
	_ = sy
	my := mp.Y + y0 - r.Min.Y
	_ = my
	sx0 := sp.X + x0 - r.Min.X
	_ = sx0
	mx0 := mp.X + x0 - r.Min.X
	_ = mx0
	sx1 := sx0 + (x1 - x0)
	_ = sx1
	i0 := dst.PixOffset(x0, y0)
	_ = i0
	var di int32 = dx * 4
	_ = di
	for y := y0; y != y1; y, sy, my = y+dy, sy+dy, my+dy {
		for i, sx, mx := i0, sx0, mx0; sx != sx1; i, sx, mx = i+di, sx+dx, mx+dx {
			mi := mask.PixOffset(mx, my)
			_ = mi
			ma := uint32(mask.Pix[mi])
			_ = ma
			ma |= ma << 8
			si := src.PixOffset(sx, sy)
			_ = si
			sv := uint32(src.Pix[si])
			_ = sv
			sv |= sv << 8
			sa := uint32(0xffff)
			_ = sa
			dr := uint32(dst.Pix[i+0])
			_ = dr
			dg := uint32(dst.Pix[i+1])
			_ = dg
			db := uint32(dst.Pix[i+2])
			_ = db
			da := uint32(dst.Pix[i+3])
			_ = da

			a := (maxChannel - (sa * ma / maxChannel)) * 0x101
			_ = a
			dst.Pix[i+0] = uint8((dr*a + sv*ma) / maxChannel >> 8)
			dst.Pix[i+1] = uint8((dg*a + sv*ma) / maxChannel >> 8)
			dst.Pix[i+2] = uint8((db*a + sv*ma) / maxChannel >> 8)
			dst.Pix[i+3] = uint8((da*a + sa*ma) / maxChannel >> 8)
		}
		i0 += dy * dst.Stride
	}
}

func drawRGBAMaskOver(dst *image.RGBA, r image.Rectangle, src *image.RGBA, sp image.Point, mask *image.Alpha, mp image.Point) {
	var (
		x0       = r.Min.X
		x1       = r.Max.X
		dx int32 = int32(1)
	)
	_ = x0
	_ = x1
	_ = dx
	var (
		y0       = r.Min.Y
		y1       = r.Max.Y
		dy int32 = int32(1)
	)
	_ = y0
	_ = y1
	_ = dy
	if dst == src && r.Overlaps(r.Add(sp.Sub(r.Min))) {
		if sp.Y < r.Min.Y || sp.Y == r.Min.Y && sp.X < r.Min.X {
			x0, x1, dx = x1-1, x0-1, -1
			y0, y1, dy = y1-1, y0-1, -1
		}
	}
	sy := sp.Y + y0 - r.Min.Y
	_ = sy
	my := mp.Y + y0 - r.Min.Y
	_ = my
	sx0 := sp.X + x0 - r.Min.X
	_ = sx0
	mx0 := mp.X + x0 - r.Min.X
	_ = mx0
	sx1 := sx0 + (x1 - x0)
	_ = sx1
	i0 := dst.PixOffset(x0, y0)
	_ = i0
	var di int32 = dx * 4
	_ = di
	for y := y0; y != y1; y, sy, my = y+dy, sy+dy, my+dy {
		for i, sx, mx := i0, sx0, mx0; sx != sx1; i, sx, mx = i+di, sx+dx, mx+dx {
			mi := mask.PixOffset(mx, my)
			_ = mi
			ma := uint32(mask.Pix[mi])
			_ = ma
			ma |= ma << 8
			si := src.PixOffset(sx, sy)
			_ = si
			sr := uint32(src.Pix[si+0])
			_ = sr
			sg := uint32(src.Pix[si+1])
			_ = sg
			sb := uint32(src.Pix[si+2])
			_ = sb
			sa := uint32(src.Pix[si+3])
			_ = sa
			sr |= sr << 8
			sg |= sg << 8
			sb |= sb << 8
			sa |= sa << 8
			dr := uint32(dst.Pix[i+0])
			_ = dr
			dg := uint32(dst.Pix[i+1])
			_ = dg
			db := uint32(dst.Pix[i+2])
			_ = db
			da := uint32(dst.Pix[i+3])
			_ = da

			a := (maxChannel - (sa * ma / maxChannel)) * 0x101
			_ = a
			dst.Pix[i+0] = uint8((dr*a + sr*ma) / maxChannel >> 8)
			dst.Pix[i+1] = uint8((dg*a + sg*ma) / maxChannel >> 8)
			dst.Pix[i+2] = uint8((db*a + sb*ma) / maxChannel >> 8)
			dst.Pix[i+3] = uint8((da*a + sa*ma) / maxChannel >> 8)
		}
		i0 += dy * dst.Stride
	}
}

func drawRGBA64ImageMaskOver(dst *image.RGBA, r image.Rectangle, src image.RGBA64Image, sp image.Point, mask *image.Alpha, mp image.Point) {
	var (
		x0       = r.Min.X
		x1       = r.Max.X
		dx int32 = int32(1)
	)
	_ = x0
	_ = x1
	_ = dx
	var (
		y0       = r.Min.Y
		y1       = r.Max.Y
		dy int32 = int32(1)
	)
	_ = y0
	_ = y1
	_ = dy
	if image.Image(dst) == src && r.Overlaps(r.Add(sp.Sub(r.Min))) {
		if sp.Y < r.Min.Y || sp.Y == r.Min.Y && sp.X < r.Min.X {
			x0, x1, dx = x1-1, x0-1, -1
			y0, y1, dy = y1-1, y0-1, -1
		}
	}
	sy := sp.Y + y0 - r.Min.Y
	_ = sy
	my := mp.Y + y0 - r.Min.Y
	_ = my
	sx0 := sp.X + x0 - r.Min.X
	_ = sx0
	mx0 := mp.X + x0 - r.Min.X
	_ = mx0
	sx1 := sx0 + (x1 - x0)
	_ = sx1
	i0 := dst.PixOffset(x0, y0)
	_ = i0
	var di int32 = dx * 4
	_ = di
	for y := y0; y != y1; y, sy, my = y+dy, sy+dy, my+dy {
		for i, sx, mx := i0, sx0, mx0; sx != sx1; i, sx, mx = i+di, sx+dx, mx+dx {
			mi := mask.PixOffset(mx, my)
			_ = mi
			ma := uint32(mask.Pix[mi])
			_ = ma
			ma |= ma << 8
			srgba := src.RGBA64At(sx, sy)
			_ = srgba
			dr := uint32(dst.Pix[i+0])
			_ = dr
			dg := uint32(dst.Pix[i+1])
			_ = dg
			db := uint32(dst.Pix[i+2])
			_ = db
			da := uint32(dst.Pix[i+3])
			_ = da

			a := (maxChannel - (uint32(srgba.A) * ma / maxChannel)) * 0x101
			_ = a
			dst.Pix[i+0] = uint8((dr*a + uint32(srgba.R)*ma) / maxChannel >> 8)
			dst.Pix[i+1] = uint8((dg*a + uint32(srgba.G)*ma) / maxChannel >> 8)
			dst.Pix[i+2] = uint8((db*a + uint32(srgba.B)*ma) / maxChannel >> 8)
			dst.Pix[i+3] = uint8((da*a + uint32(srgba.A)*ma) / maxChannel >> 8)
		}
		i0 += dy * dst.Stride
	}
}

func drawRGBA(dst *image.RGBA, r image.Rectangle, src image.Image, sp image.Point, mask image.Image, mp image.Point, op Op) {
	var (
		x0       = r.Min.X
		x1       = r.Max.X
		dx int32 = int32(1)
	)
	_ = x0
	_ = x1
	_ = dx
	var (
		y0       = r.Min.Y
		y1       = r.Max.Y
		dy int32 = int32(1)
	)
	_ = y0
	_ = y1
	_ = dy
	if image.Image(dst) == src && r.Overlaps(r.Add(sp.Sub(r.Min))) {
		if sp.Y < r.Min.Y || sp.Y == r.Min.Y && sp.X < r.Min.X {
			x0, x1, dx = x1-1, x0-1, -1
			y0, y1, dy = y1-1, y0-1, -1
		}
	}
	sy := sp.Y + y0 - r.Min.Y
	_ = sy
	my := mp.Y + y0 - r.Min.Y
	_ = my
	sx0 := sp.X + x0 - r.Min.X
	_ = sx0
	mx0 := mp.X + x0 - r.Min.X
	_ = mx0
	sx1 := sx0 + (x1 - x0)
	_ = sx1
	i0 := dst.PixOffset(x0, y0)
	_ = i0
	var di int32 = dx * 4
	_ = di

	if src0, okta := src.(image.RGBA64Image); okta && (src0 != nil) {
		if mask == nil {
			if op == Over {
				for y := y0; y != y1; y, sy, my = y+dy, sy+dy, my+dy {
					for i, sx, mx := i0, sx0, mx0; sx != sx1; i, sx, mx = i+di, sx+dx, mx+dx {
						srgba := src0.RGBA64At(sx, sy)
						_ = srgba
						dr := uint32(dst.Pix[i+0])
						_ = dr
						dg := uint32(dst.Pix[i+1])
						_ = dg
						db := uint32(dst.Pix[i+2])
						_ = db
						da := uint32(dst.Pix[i+3])
						_ = da
						a := (maxChannel - uint32(srgba.A)) * 0x101
						_ = a
						dst.Pix[i+0] = uint8((dr*a/maxChannel + uint32(srgba.R)) >> 8)
						dst.Pix[i+1] = uint8((dg*a/maxChannel + uint32(srgba.G)) >> 8)
						dst.Pix[i+2] = uint8((db*a/maxChannel + uint32(srgba.B)) >> 8)
						dst.Pix[i+3] = uint8((da*a/maxChannel + uint32(srgba.A)) >> 8)
					}
					i0 += dy * dst.Stride
				}
			} else {
				for y := y0; y != y1; y, sy, my = y+dy, sy+dy, my+dy {
					for i, sx, mx := i0, sx0, mx0; sx != sx1; i, sx, mx = i+di, sx+dx, mx+dx {
						srgba := src0.RGBA64At(sx, sy)
						_ = srgba
						d := moxierun.Reslice3(dst.Pix, int32(i), int32(i+4), int32(i+4))
						_ = d
						_ = d
						dst.Pix[i+0] = uint8(srgba.R >> 8)
						dst.Pix[i+1] = uint8(srgba.G >> 8)
						dst.Pix[i+2] = uint8(srgba.B >> 8)
						dst.Pix[i+3] = uint8(srgba.A >> 8)
					}
					i0 += dy * dst.Stride
				}
			}
			return
		} else if mask0, oktb := mask.(image.RGBA64Image); oktb && mask0 != nil {
			if op == Over {
				for y := y0; y != y1; y, sy, my = y+dy, sy+dy, my+dy {
					for i, sx, mx := i0, sx0, mx0; sx != sx1; i, sx, mx = i+di, sx+dx, mx+dx {
						ma := uint32(mask0.RGBA64At(mx, my).A)
						_ = ma
						srgba := src0.RGBA64At(sx, sy)
						_ = srgba
						d := moxierun.Reslice3(dst.Pix, int32(i), int32(i+4), int32(i+4))
						_ = d
						dr := uint32(dst.Pix[i+0])
						_ = dr
						dg := uint32(dst.Pix[i+1])
						_ = dg
						db := uint32(dst.Pix[i+2])
						_ = db
						da := uint32(dst.Pix[i+3])
						_ = da
						a := (maxChannel - (uint32(srgba.A) * ma / maxChannel)) * 0x101
						_ = a
						dst.Pix[i+0] = uint8((dr*a + uint32(srgba.R)*ma) / maxChannel >> 8)
						dst.Pix[i+1] = uint8((dg*a + uint32(srgba.G)*ma) / maxChannel >> 8)
						dst.Pix[i+2] = uint8((db*a + uint32(srgba.B)*ma) / maxChannel >> 8)
						dst.Pix[i+3] = uint8((da*a + uint32(srgba.A)*ma) / maxChannel >> 8)
					}
					i0 += dy * dst.Stride
				}
			} else {
				for y := y0; y != y1; y, sy, my = y+dy, sy+dy, my+dy {
					for i, sx, mx := i0, sx0, mx0; sx != sx1; i, sx, mx = i+di, sx+dx, mx+dx {
						ma := uint32(mask0.RGBA64At(mx, my).A)
						_ = ma
						srgba := src0.RGBA64At(sx, sy)
						_ = srgba
						d := moxierun.Reslice3(dst.Pix, int32(i), int32(i+4), int32(i+4))
						_ = d
						dst.Pix[i+0] = uint8(uint32(srgba.R) * ma / maxChannel >> 8)
						dst.Pix[i+1] = uint8(uint32(srgba.G) * ma / maxChannel >> 8)
						dst.Pix[i+2] = uint8(uint32(srgba.B) * ma / maxChannel >> 8)
						dst.Pix[i+3] = uint8(uint32(srgba.A) * ma / maxChannel >> 8)
					}
					i0 += dy * dst.Stride
				}
			}
			return
		}
	}

	for y := y0; y != y1; y, sy, my = y+dy, sy+dy, my+dy {
		for i, sx, mx := i0, sx0, mx0; sx != sx1; i, sx, mx = i+di, sx+dx, mx+dx {
			ma := uint32(maxChannel)
			_ = ma
			if mask != nil {
				_, _, _, ma = mask.At(mx, my).RGBA()
			}
			sr, sg, sb, sa := src.At(sx, sy).RGBA()
			_ = sr
			_ = sg
			_ = sb
			_ = sa
			d := moxierun.Reslice3(dst.Pix, int32(i), int32(i+4), int32(i+4))
			_ = d
			_ = d
			if op == Over {
				dr := uint32(dst.Pix[i+0])
				_ = dr
				dg := uint32(dst.Pix[i+1])
				_ = dg
				db := uint32(dst.Pix[i+2])
				_ = db
				da := uint32(dst.Pix[i+3])
				_ = da

				a := (maxChannel - (sa * ma / maxChannel)) * 0x101
				_ = a
				dst.Pix[i+0] = uint8((dr*a + sr*ma) / maxChannel >> 8)
				dst.Pix[i+1] = uint8((dg*a + sg*ma) / maxChannel >> 8)
				dst.Pix[i+2] = uint8((db*a + sb*ma) / maxChannel >> 8)
				dst.Pix[i+3] = uint8((da*a + sa*ma) / maxChannel >> 8)
			} else {
				dst.Pix[i+0] = uint8(sr * ma / maxChannel >> 8)
				dst.Pix[i+1] = uint8(sg * ma / maxChannel >> 8)
				dst.Pix[i+2] = uint8(sb * ma / maxChannel >> 8)
				dst.Pix[i+3] = uint8(sa * ma / maxChannel >> 8)
			}
		}
		i0 += dy * dst.Stride
	}
}

func clamp(i int32) (out int32) {
	if i < 0 {
		return 0
	}
	if i > 0xffff {
		return 0xffff
	}
	return i
}

func sqDiff(x int32, y int32) (out uint32) {

	d := uint32(x - y)
	_ = d
	return (d * d) >> 2
}

type paletteEntry struct {
	C0 int32
	C1 int32
	C2 int32
	C3 int32
}

func drawPaletted(dst Image, r image.Rectangle, src image.Image, sp image.Point, floyd bool) {

	palette, pix := []paletteEntry(nil), []byte(nil)
	_ = palette
	_ = pix
	var (
		pixOff       = int32(0)
		stride int32 = int32(0)
	)
	_ = pixOff
	_ = stride
	if p, ok := dst.(*image.Paletted); ok {
		palette = make([]paletteEntry, int32(len(p.Palette)))
		for i := int32(0); i < int32(int32(len(p.Palette))); i++ {
			col := p.Palette[i]
			_ = col
			cr, cg, cb, ca := col.RGBA()
			_ = cr
			_ = cg
			_ = cb
			_ = ca
			palette[i].C0 = int32(cr)
			palette[i].C1 = int32(cg)
			palette[i].C2 = int32(cb)
			palette[i].C3 = int32(ca)
		}

		pix, stride = p.Pix, p.Stride
		pixOff = p.PixOffset(r.Min.X, r.Min.Y)
	}

	var quantErrorCurr, quantErrorNext []paletteEntry
	_ = quantErrorCurr
	_ = quantErrorNext
	if floyd {
		quantErrorCurr = make([]paletteEntry, r.Dx()+2)
		quantErrorNext = make([]paletteEntry, r.Dx()+2)
	}
	pxRGBA := func(s image.Image, x int32, y int32) (r uint32, g uint32, b uint32, a uint32) {
		return s.At(x, y).RGBA()
	}
	_ = pxRGBA

	switch src.(type) {
	case *image.RGBA:
		pxRGBA = func(s image.Image, x int32, y int32) (r uint32, g uint32, b uint32, a uint32) {
			c := func() color.RGBA {
				__moxie_recv := s.(*image.RGBA)
				return __moxie_recv.RGBAAt(x, y)
			}()
			_ = c
			return c.RGBA()
		}
	case *image.NRGBA:
		pxRGBA = func(s image.Image, x int32, y int32) (r uint32, g uint32, b uint32, a uint32) {
			c := func() color.NRGBA {
				__moxie_recv := s.(*image.NRGBA)
				return __moxie_recv.NRGBAAt(x, y)
			}()
			_ = c
			return c.RGBA()
		}
	case *image.YCbCr:
		pxRGBA = func(s image.Image, x int32, y int32) (r uint32, g uint32, b uint32, a uint32) {
			c := func() color.YCbCr {
				__moxie_recv := s.(*image.YCbCr)
				return __moxie_recv.YCbCrAt(x, y)
			}()
			_ = c
			return c.RGBA()
		}
	}

	out := color.RGBA64{A: 0xffff}
	_ = out
	for y := int32(0); y != r.Dy(); y++ {
		for x := int32(0); x != r.Dx(); x++ {

			sr, sg, sb, sa := pxRGBA(src, sp.X+x, sp.Y+y)
			_ = sr
			_ = sg
			_ = sb
			_ = sa
			er, eg, eb, ea := int32(sr), int32(sg), int32(sb), int32(sa)
			_ = er
			_ = eg
			_ = eb
			_ = ea
			if floyd {
				er = clamp(er + quantErrorCurr[x+1].C0/16)
				eg = clamp(eg + quantErrorCurr[x+1].C1/16)
				eb = clamp(eb + quantErrorCurr[x+1].C2/16)
				ea = clamp(ea + quantErrorCurr[x+1].C3/16)
			}
			if palette != nil {
				var (
					bestIndex int32 = int32(0)
					bestSum         = uint32(1<<32 - 1)
				)
				_ = bestIndex
				_ = bestSum
				for __moxie_i, p := range palette {
					_ = __moxie_i
					_ = p
					var index int32 = int32(__moxie_i)
					_ = index
					sum := sqDiff(er, p.C0) + sqDiff(eg, p.C1) + sqDiff(eb, p.C2) + sqDiff(ea, p.C3)
					_ = sum
					if sum < bestSum {
						bestIndex, bestSum = index, sum
						if sum == 0 {
							break
						}
					}
				}
				pix[pixOff+y*stride+x] = byte(bestIndex)
				if !floyd {
					continue
				}
				er -= palette[bestIndex].C0
				eg -= palette[bestIndex].C1
				eb -= palette[bestIndex].C2
				ea -= palette[bestIndex].C3
			} else {
				out.R = uint16(er)
				out.G = uint16(eg)
				out.B = uint16(eb)
				out.A = uint16(ea)

				dst.Set(r.Min.X+x, r.Min.Y+y, &out)
				if !floyd {
					continue
				}
				sr, sg, sb, sa = dst.At(r.Min.X+x, r.Min.Y+y).RGBA()
				er -= int32(sr)
				eg -= int32(sg)
				eb -= int32(sb)
				ea -= int32(sa)
			}

			quantErrorNext[x+0].C0 += er * 3
			quantErrorNext[x+0].C1 += eg * 3
			quantErrorNext[x+0].C2 += eb * 3
			quantErrorNext[x+0].C3 += ea * 3
			quantErrorNext[x+1].C0 += er * 5
			quantErrorNext[x+1].C1 += eg * 5
			quantErrorNext[x+1].C2 += eb * 5
			quantErrorNext[x+1].C3 += ea * 5
			quantErrorNext[x+2].C0 += er * 1
			quantErrorNext[x+2].C1 += eg * 1
			quantErrorNext[x+2].C2 += eb * 1
			quantErrorNext[x+2].C3 += ea * 1
			quantErrorCurr[x+2].C0 += er * 7
			quantErrorCurr[x+2].C1 += eg * 7
			quantErrorCurr[x+2].C2 += eb * 7
			quantErrorCurr[x+2].C3 += ea * 7
		}

		if floyd {
			quantErrorCurr, quantErrorNext = quantErrorNext, quantErrorCurr
			clear(quantErrorNext)
		}
	}
}

//mxtogo:generated stringer
func (v floydSteinberg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v paletteEntry) String() string {
	return string(moxierun.Render(v))
}
