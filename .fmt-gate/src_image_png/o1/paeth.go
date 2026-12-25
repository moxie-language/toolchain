package png

var intSize int32 = 32 << (^uint32(0) >> 63)

func abs(x int32) (out int32) {

	m := x >> (intSize - 1)
	_ = m

	return (x ^ m) - m
}

func paeth(a uint8, b uint8, c uint8) (out uint8) {

	pc := int32(c)
	_ = pc
	pa := int32(b) - pc
	_ = pa
	pb := int32(a) - pc
	_ = pb
	pc = abs(pa + pb)
	pa = abs(pa)
	pb = abs(pb)
	if pa <= pb && pa <= pc {
		return a
	} else if pb <= pc {
		return b
	}
	return c
}

func filterPaeth(data []byte, prev []byte, off int32, bytesPerPixel int32) {
	var a, b, c, pa, pb, pc int32
	_ = a
	_ = b
	_ = c
	_ = pa
	_ = pb
	_ = pc
	n := int32(int32(len(data))) - off
	_ = n
	for i := int32(0); i < bytesPerPixel; i++ {
		a, c = 0, 0
		for j := int32(i); j < n; j += bytesPerPixel {
			b = int32(prev[off+j])
			pa = b - c
			pb = a - c
			pc = abs(pa + pb)
			pa = abs(pa)
			pb = abs(pb)
			if pa <= pb && pa <= pc {

			} else if pb <= pc {
				a = b
			} else {
				a = c
			}
			a += int32(data[off+j])
			a &= 0xff
			data[off+j] = uint8(a)
			c = b
		}
	}
}
