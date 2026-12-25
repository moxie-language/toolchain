package imageutil

import (
	"moxieout/image"
)

func DrawYCbCr(dst *image.RGBA, r image.Rectangle, src *image.YCbCr, sp image.Point) (ok bool) {

	x0 := (r.Min.X - dst.Rect.Min.X) * 4
	_ = x0
	x1 := (r.Max.X - dst.Rect.Min.X) * 4
	_ = x1
	y0 := r.Min.Y - dst.Rect.Min.Y
	_ = y0
	y1 := r.Max.Y - dst.Rect.Min.Y
	_ = y1
	switch src.SubsampleRatio {
	case image.YCbCrSubsampleRatio444:
		for y, sy := y0, sp.Y; y != y1; y, sy = y+1, sy+1 {
			drow := y * dst.Stride
			_ = drow
			yi := (sy-src.Rect.Min.Y)*src.YStride + (sp.X - src.Rect.Min.X)
			_ = yi
			ci := (sy-src.Rect.Min.Y)*src.CStride + (sp.X - src.Rect.Min.X)
			_ = ci
			for x := x0; x != x1; x, yi, ci = x+4, yi+1, ci+1 {

				yy1 := int32(src.Y[yi]) * 0x10101
				_ = yy1
				cb1 := int32(src.Cb[ci]) - 128
				_ = cb1
				cr1 := int32(src.Cr[ci]) - 128
				_ = cr1

				r4 := yy1 + 91881*cr1
				_ = r4
				if uint32(r4)&0xff000000 == 0 {
					r4 >>= 16
				} else {
					r4 = ^(r4 >> 31)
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

				dst.Pix[drow+x] = uint8(r4)
				dst.Pix[drow+x+1] = uint8(g)
				dst.Pix[drow+x+2] = uint8(b)
				dst.Pix[drow+x+3] = 255
			}
		}
	case image.YCbCrSubsampleRatio422:
		for y, sy := y0, sp.Y; y != y1; y, sy = y+1, sy+1 {
			drow := y * dst.Stride
			_ = drow
			yi := (sy-src.Rect.Min.Y)*src.YStride + (sp.X - src.Rect.Min.X)
			_ = yi
			ciBase := (sy-src.Rect.Min.Y)*src.CStride - src.Rect.Min.X/2
			_ = ciBase
			for x, sx := x0, sp.X; x != x1; x, sx, yi = x+4, sx+1, yi+1 {
				ci := ciBase + sx/2
				_ = ci

				yy1 := int32(src.Y[yi]) * 0x10101
				_ = yy1
				cb1 := int32(src.Cb[ci]) - 128
				_ = cb1
				cr1 := int32(src.Cr[ci]) - 128
				_ = cr1

				r3 := yy1 + 91881*cr1
				_ = r3
				if uint32(r3)&0xff000000 == 0 {
					r3 >>= 16
				} else {
					r3 = ^(r3 >> 31)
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

				dst.Pix[drow+x] = uint8(r3)
				dst.Pix[drow+x+1] = uint8(g)
				dst.Pix[drow+x+2] = uint8(b)
				dst.Pix[drow+x+3] = 255
			}
		}
	case image.YCbCrSubsampleRatio420:
		for y, sy := y0, sp.Y; y != y1; y, sy = y+1, sy+1 {
			drow := y * dst.Stride
			_ = drow
			yi := (sy-src.Rect.Min.Y)*src.YStride + (sp.X - src.Rect.Min.X)
			_ = yi
			ciBase := (sy/2-src.Rect.Min.Y/2)*src.CStride - src.Rect.Min.X/2
			_ = ciBase
			for x, sx := x0, sp.X; x != x1; x, sx, yi = x+4, sx+1, yi+1 {
				ci := ciBase + sx/2
				_ = ci

				yy1 := int32(src.Y[yi]) * 0x10101
				_ = yy1
				cb1 := int32(src.Cb[ci]) - 128
				_ = cb1
				cr1 := int32(src.Cr[ci]) - 128
				_ = cr1

				r2 := yy1 + 91881*cr1
				_ = r2
				if uint32(r2)&0xff000000 == 0 {
					r2 >>= 16
				} else {
					r2 = ^(r2 >> 31)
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

				dst.Pix[drow+x] = uint8(r2)
				dst.Pix[drow+x+1] = uint8(g)
				dst.Pix[drow+x+2] = uint8(b)
				dst.Pix[drow+x+3] = 255
			}
		}
	case image.YCbCrSubsampleRatio440:
		for y, sy := y0, sp.Y; y != y1; y, sy = y+1, sy+1 {
			drow := y * dst.Stride
			_ = drow
			yi := (sy-src.Rect.Min.Y)*src.YStride + (sp.X - src.Rect.Min.X)
			_ = yi
			ci := (sy/2-src.Rect.Min.Y/2)*src.CStride + (sp.X - src.Rect.Min.X)
			_ = ci
			for x := x0; x != x1; x, yi, ci = x+4, yi+1, ci+1 {

				yy1 := int32(src.Y[yi]) * 0x10101
				_ = yy1
				cb1 := int32(src.Cb[ci]) - 128
				_ = cb1
				cr1 := int32(src.Cr[ci]) - 128
				_ = cr1

				r1 := yy1 + 91881*cr1
				_ = r1
				if uint32(r1)&0xff000000 == 0 {
					r1 >>= 16
				} else {
					r1 = ^(r1 >> 31)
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

				dst.Pix[drow+x] = uint8(r1)
				dst.Pix[drow+x+1] = uint8(g)
				dst.Pix[drow+x+2] = uint8(b)
				dst.Pix[drow+x+3] = 255
			}
		}
	default:
		return false
	}
	return true
}
