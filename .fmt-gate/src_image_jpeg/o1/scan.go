package jpeg

import (
	"moxieout/image"
	"moxieout/moxierun"
)

func newProgCoeffs(n int32) (out []block) {
	out = make([]block, n)
	for k := int32(0); k < n; k++ {
		out[k] = newBlock()
	}
	return out
}

type scanComponent struct {
	compIndex uint8
	td        uint8
	ta        uint8
}

func (d *decoder) makeImg(mxx int32, myy int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).makeImg called on nil"))
	}
	if d.nComp == 1 {
		g := image.NewGray(image.Rect(0, 0, 8*mxx, 8*myy))
		_ = g
		d.img1 = g.SubImage(image.Rect(0, 0, d.width, d.height)).(*image.Gray)
		return
	}
	h0 := d.comp[0].h
	_ = h0
	v0 := d.comp[0].v
	_ = v0
	hRatio := h0 / d.comp[1].h
	_ = hRatio
	vRatio := v0 / d.comp[1].v
	_ = vRatio
	var subsampleRatio image.YCbCrSubsampleRatio
	_ = subsampleRatio
	switch hRatio<<4 | vRatio {
	case 0x11:
		subsampleRatio = image.YCbCrSubsampleRatio444
	case 0x12:
		subsampleRatio = image.YCbCrSubsampleRatio440
	case 0x21:
		subsampleRatio = image.YCbCrSubsampleRatio422
	case 0x22:
		subsampleRatio = image.YCbCrSubsampleRatio420
	case 0x41:
		subsampleRatio = image.YCbCrSubsampleRatio411
	case 0x42:
		subsampleRatio = image.YCbCrSubsampleRatio410
	default:
		moxierun.Fatal(moxierun.Lit("unreachable"))
	}
	m := image.NewYCbCr(image.Rect(0, 0, 8*h0*mxx, 8*v0*myy), subsampleRatio)
	_ = m
	d.img3 = m.SubImage(image.Rect(0, 0, d.width, d.height)).(*image.YCbCr)
	if d.nComp == 4 {
		h3, v3 := d.comp[3].h, d.comp[3].v
		_ = h3
		_ = v3
		d.blackPix = make([]byte, 8*h3*mxx*8*v3*myy)
		d.blackStride = 8 * h3 * mxx
	}
}

func (d *decoder) processSOS(n int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).processSOS called on nil"))
	}
	unzig := _unzig()
	_ = unzig

	var (
		err       error
		cs        byte
		compIndex int32
		sComp     uint8
		hi        int32
		vi        int32
		q         int32
		zig       int32
		value     uint8
		dcDelta   int32
		huff      *huffman
		val0      uint8
		val1      uint8
		ac        int32
		bitsVal   uint32
	)
	_ = err
	_ = cs
	_ = compIndex
	_ = sComp
	_ = hi
	_ = vi
	_ = q
	_ = zig
	_ = value
	_ = dcDelta
	_ = huff
	_ = val0
	_ = val1
	_ = ac
	_ = bitsVal

	if d.nComp == 0 {
		return newFormatError(moxierun.Lit("missing SOF marker"))
	}
	if n < 6 || 4+2*d.nComp < n || n%2 != 0 {
		return newFormatError(moxierun.Lit("SOS has wrong length"))
	}
	if err = d.readFullAt(d.tmp, 0, n); err != nil {
		return err
	}
	nComp := int32(d.tmp[0])
	_ = nComp
	if n != 4+2*nComp {
		return newFormatError(moxierun.Lit("SOS length inconsistent with number of components"))
	}
	scan := make([]scanComponent, maxComponents)
	_ = scan
	var totalHV int32 = 0
	_ = totalHV
	for i := int32(0); i < nComp; i++ {
		cs = d.tmp[1+2*i]
		compIndex = -1

		for j := int32(0); j < d.nComp; j++ {
			if cs == d.comp[j].c {
				compIndex = j
			}
		}
		if compIndex < 0 {
			return newFormatError(moxierun.Lit("unknown component selector"))
		}
		scan[i].compIndex = uint8(compIndex)

		for j := int32(0); j < i; j++ {
			if scan[i].compIndex == scan[j].compIndex {
				return newFormatError(moxierun.Lit("repeated component selector"))
			}
		}
		totalHV += d.comp[compIndex].h * d.comp[compIndex].v

		scan[i].td = d.tmp[2+2*i] >> 4
		if t := scan[i].td; t > maxTh || (d.baseline && t > 1) {
			return newFormatError(moxierun.Lit("bad Td value"))
		}
		scan[i].ta = d.tmp[2+2*i] & 0x0f
		if t := scan[i].ta; t > maxTh || (d.baseline && t > 1) {
			return newFormatError(moxierun.Lit("bad Ta value"))
		}
	}

	if d.nComp > 1 && totalHV > 10 {
		return newFormatError(moxierun.Lit("total sampling factors too large"))
	}

	zigStart, zigEnd, ah, al := int32(0), int32(blockSize-1), uint32(0), uint32(0)
	_ = zigStart
	_ = zigEnd
	_ = ah
	_ = al
	if d.progressive {
		zigStart = int32(d.tmp[1+2*nComp])
		zigEnd = int32(d.tmp[2+2*nComp])
		ah = uint32(d.tmp[3+2*nComp] >> 4)
		al = uint32(d.tmp[3+2*nComp] & 0x0f)
		if (zigStart == 0 && zigEnd != 0) || zigStart > zigEnd || blockSize <= zigEnd {
			return newFormatError(moxierun.Lit("bad spectral selection bounds"))
		}
		if zigStart != 0 && nComp != 1 {
			return newFormatError(moxierun.Lit("progressive AC coefficients for more than one component"))
		}
		if ah != 0 && ah != al+1 {
			return newFormatError(moxierun.Lit("bad successive approximation values"))
		}
	}

	h0, v0 := d.comp[0].h, d.comp[0].v
	_ = h0
	_ = v0
	mxx := (d.width + 8*h0 - 1) / (8 * h0)
	_ = mxx
	myy := (d.height + 8*v0 - 1) / (8 * v0)
	_ = myy
	if d.img1 == nil && d.img3 == nil {
		d.makeImg(mxx, myy)
	}
	if d.progressive {
		for i := int32(0); i < nComp; i++ {
			sComp = scan[i].compIndex
			if d.progCoeffs[sComp] == nil {
				d.progCoeffs[sComp] = newProgCoeffs(mxx * myy * d.comp[sComp].h * d.comp[sComp].v)
			}
		}
	}
	d.bits = bits{}
	var (
		mcu         int32 = int32(0)
		expectedRST       = uint8(rst0Marker)
	)
	_ = mcu
	_ = expectedRST
	var (
		b  block
		dc []int32

		bx, by     int32
		blockCount int32
	)
	_ = b
	_ = dc
	_ = bx
	_ = by
	_ = blockCount

	b = newBlock()
	dc = make([]int32, maxComponents)
	for my := int32(0); my < myy; my++ {
		for mx := int32(0); mx < mxx; mx++ {
			for i := int32(0); i < nComp; i++ {
				sComp = scan[i].compIndex
				hi = d.comp[sComp].h
				vi = d.comp[sComp].v
				for j := int32(0); j < hi*vi; j++ {

					if nComp != 1 {
						bx = hi*mx + j%hi
						by = vi*my + j/hi
					} else {
						q = mxx * hi
						bx = blockCount % q
						by = blockCount / q
						blockCount++
						if bx*8 >= d.width || by*8 >= d.height {
							continue
						}
					}

					if d.progressive {
						b = d.progCoeffs[sComp][by*mxx*hi+bx]
					} else {
						clear(b)
					}
					if ah != 0 {
						if err = d.refine(b, &d.huff[acTable][scan[i].ta], zigStart, zigEnd, 1<<al); err != nil {
							return err
						}
					} else {
						zig = zigStart
						if zig == 0 {
							zig++

							value, err = d.decodeHuffman(&d.huff[dcTable][scan[i].td])
							if err != nil {
								return err
							}
							if value > 16 {
								return newUnsupportedError(moxierun.Lit("excessive DC component"))
							}
							dcDelta, err = d.receiveExtend(value)
							if err != nil {
								return err
							}
							dc[sComp] += dcDelta
							b[0] = dc[sComp] << al
						}
						if zig <= zigEnd && d.eobRun > 0 {
							d.eobRun--
						} else {

							huff = &d.huff[acTable][scan[i].ta]
							for ; zig <= zigEnd; zig++ {
								value, err = d.decodeHuffman(huff)
								if err != nil {
									return err
								}
								val0 = value >> 4
								val1 = value & 0x0f
								if val1 != 0 {
									zig += int32(val0)
									if zig > zigEnd {
										break
									}
									ac, err = d.receiveExtend(val1)
									if err != nil {
										return err
									}
									b[unzig[zig]] = ac << al
								} else {
									if val0 != 0x0f {
										d.eobRun = uint16(1 << val0)
										if val0 != 0 {
											bitsVal, err = d.decodeBits(int32(val0))
											if err != nil {
												return err
											}
											d.eobRun |= uint16(bitsVal)
										}
										d.eobRun--
										break
									}
									zig += 0x0f
								}
							}
						}
					}
					if d.progressive {

						d.progCoeffs[sComp][by*mxx*hi+bx] = b

						continue
					}
					if err = d.reconstructBlock(b, bx, by, int32(sComp)); err != nil {
						return err
					}
				}

			}

			mcu++
			if d.ri > 0 && mcu%d.ri == 0 && mcu < mxx*myy {

				if err = d.readFullAt(d.tmp, 0, 2); err != nil {
					return err
				} else if d.tmp[0] != 0xff || d.tmp[1] != expectedRST {
					if err = d.findRST(expectedRST); err != nil {
						return err
					}
				}
				expectedRST++
				if expectedRST == rst7Marker+1 {
					expectedRST = rst0Marker
				}

				d.bits = bits{}

				clear(dc)

				d.eobRun = 0
			}
		}

	}

	return nil
}

func (d *decoder) refine(b block, h *huffman, zigStart int32, zigEnd int32, delta int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).refine called on nil"))
	}
	unzig := _unzig()
	_ = unzig

	var z int32
	_ = z
	var value uint8
	_ = value
	var err error
	_ = err
	var val0 uint8
	_ = val0
	var val1 uint8
	_ = val1
	var bitsVal uint32
	_ = bitsVal
	var bit bool
	_ = bit

	if zigStart == 0 {
		if zigEnd != 0 {
			moxierun.Fatal(moxierun.Lit("unreachable"))
		}
		bit, err = d.decodeBit()
		if err != nil {
			return err
		}
		if bit {
			b[0] |= delta
		}
		return nil
	}

	zig := zigStart
	_ = zig
	if d.eobRun == 0 {
	loop:
		for ; zig <= zigEnd; zig++ {
			z = 0
			value, err = d.decodeHuffman(h)
			if err != nil {
				return err
			}
			val0 = value >> 4
			val1 = value & 0x0f
			switch val1 {
			case 0:
				if val0 != 0x0f {
					d.eobRun = uint16(1 << val0)
					if val0 != 0 {
						bitsVal, err = d.decodeBits(int32(val0))
						if err != nil {
							return err
						}
						d.eobRun |= uint16(bitsVal)
					}
					break loop
				}
			case 1:
				z = delta
				bit, err = d.decodeBit()
				if err != nil {
					return err
				}
				if !bit {
					z = -z
				}
			default:
				return newFormatError(moxierun.Lit("unexpected Huffman code"))
			}
			zig, err = d.refineNonZeroes(b, zig, zigEnd, int32(val0), delta)
			if err != nil {
				return err
			}
			if zig > zigEnd {
				return newFormatError(moxierun.Lit("too many coefficients"))
			}
			if z != 0 {
				b[unzig[zig]] = z
			}
		}
	}
	if d.eobRun > 0 {
		d.eobRun--
		if _, err = d.refineNonZeroes(b, zig, zigEnd, -1, delta); err != nil {
			return err
		}
	}
	return nil
}

func (d *decoder) refineNonZeroes(b block, zig int32, zigEnd int32, nz int32, delta int32) (out int32, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).refineNonZeroes called on nil"))
	}
	unzig := _unzig()
	_ = unzig
	for ; zig <= zigEnd; zig++ {
		u := unzig[zig]
		_ = u
		if b[u] == 0 {
			if nz == 0 {
				break
			}
			nz--
			continue
		}
		bit, err := d.decodeBit()
		_ = bit
		_ = err
		if err != nil {
			return 0, err
		}
		if !bit {
			continue
		}
		if b[u] >= 0 {
			b[u] += delta
		} else {
			b[u] -= delta
		}
	}
	return zig, nil
}

func (d *decoder) reconstructProgressiveImage() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).reconstructProgressiveImage called on nil"))
	}

	h0 := d.comp[0].h
	_ = h0
	mxx := (d.width + 8*h0 - 1) / (8 * h0)
	_ = mxx
	for i := int32(0); i < d.nComp; i++ {
		if d.progCoeffs[i] == nil {
			continue
		}
		v := 8 * d.comp[0].v / d.comp[i].v
		_ = v
		h := 8 * d.comp[0].h / d.comp[i].h
		_ = h
		stride := mxx * d.comp[i].h
		_ = stride
		for by := int32(0); by*v < d.height; by++ {
			for bx := int32(0); bx*h < d.width; bx++ {
				if err := d.reconstructBlock(d.progCoeffs[i][by*stride+bx], bx, by, i); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (d *decoder) reconstructBlock(b block, bx int32, by int32, compIndex int32) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).reconstructBlock called on nil"))
	}
	unzig := _unzig()
	_ = unzig

	qt := d.quant[d.comp[compIndex].tq]
	_ = qt
	for zig := int32(0); zig < blockSize; zig++ {
		b[unzig[zig]] *= qt[zig]
	}
	idct(b)

	dst, dstOff, stride := []byte(nil), int32(0), int32(0)
	_ = dst
	_ = dstOff
	_ = stride
	if d.nComp == 1 {
		dst, dstOff, stride = d.img1.Pix, 8*(by*d.img1.Stride+bx), d.img1.Stride
	} else {
		switch compIndex {
		case 0:
			dst, dstOff, stride = d.img3.Y, 8*(by*d.img3.YStride+bx), d.img3.YStride
		case 1:
			dst, dstOff, stride = d.img3.Cb, 8*(by*d.img3.CStride+bx), d.img3.CStride
		case 2:
			dst, dstOff, stride = d.img3.Cr, 8*(by*d.img3.CStride+bx), d.img3.CStride
		case 3:
			dst, dstOff, stride = d.blackPix, 8*(by*d.blackStride+bx), d.blackStride
		default:
			return newUnsupportedError(moxierun.Lit("too many components"))
		}
	}

	var y8 int32
	_ = y8
	var yStride int32
	_ = yStride
	var c int32
	_ = c
	for y := int32(0); y < 8; y++ {
		y8 = y * 8
		yStride = y * stride
		for x := int32(0); x < 8; x++ {
			c = b[y8+x]
			if c < -128 {
				c = 0
			} else if c > 127 {
				c = 255
			} else {
				c += 128
			}
			dst[dstOff+yStride+x] = uint8(c)
		}
	}
	return nil
}

func (d *decoder) findRST(expectedRST uint8) (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: jpeg.(*decoder).findRST called on nil"))
	}

	var i int32
	_ = i
	for {

		i = 0
		if d.tmp[0] == 0xff {
			if d.tmp[1] == expectedRST {
				return nil
			} else if d.tmp[1] == 0xff {
				i = 1
			} else if d.tmp[1] != 0x00 {

				return newFormatError(moxierun.Lit("bad RST marker"))
			}
		} else if d.tmp[1] == 0xff {
			d.tmp[0] = 0xff
			i = 1
		}
		if err := d.readFullAt(d.tmp, i, 2-i); err != nil {
			return err
		}
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v scanComponent) String() string {
	return string(moxierun.Render(v))
}
