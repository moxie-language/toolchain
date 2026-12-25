package jpeg

var blockSize int32 = 64

type block []int32

func newBlock() (out block) { return make([]int32, blockSize) }

var w1 int32 = 2841

var w2 int32 = 2676

var w3 int32 = 2408

var w5 int32 = 1609

var w6 int32 = 1108

var w7 int32 = 565

var w1pw7 int32 = w1 + w7

var w1mw7 int32 = w1 - w7

var w2pw6 int32 = w2 + w6

var w2mw6 int32 = w2 - w6

var w3pw5 int32 = w3 + w5

var w3mw5 int32 = w3 - w5

var r2 int32 = 181

func idct(src block) {

	for y := int32(0); y < 8; y++ {
		var y8 int32 = y * 8
		_ = y8

		s := make([]int32, 8)
		_ = s
		for i := int32(0); i < 8; i++ {
			s[i] = src[y8+i]
		}

		if s[1] == 0 && s[2] == 0 && s[3] == 0 && s[4] == 0 && s[5] == 0 && s[6] == 0 && s[7] == 0 {
			dc := s[0] << 3
			_ = dc
			for i := int32(0); i < 8; i++ {
				src[y8+i] = dc
			}
			continue
		}

		x0 := (s[0] << 11) + 128
		_ = x0
		x1 := s[4] << 11
		_ = x1
		x2 := s[6]
		_ = x2
		x3 := s[2]
		_ = x3
		x4 := s[1]
		_ = x4
		x5 := s[7]
		_ = x5
		x6 := s[5]
		_ = x6
		x7 := s[3]
		_ = x7
		var x8 int32 = w7 * (x4 + x5)
		_ = x8
		x4 = x8 + w1mw7*x4
		x5 = x8 - w1pw7*x5
		x8 = w3 * (x6 + x7)
		x6 = x8 - w3mw5*x6
		x7 = x8 - w3pw5*x7

		x8 = x0 + x1
		x0 -= x1
		x1 = w6 * (x3 + x2)
		x2 = x1 - w2pw6*x2
		x3 = x1 + w2mw6*x3
		x1 = x4 + x6
		x4 -= x6
		x6 = x5 + x7
		x5 -= x7

		x7 = x8 + x3
		x8 -= x3
		x3 = x0 + x2
		x0 -= x2
		x2 = (r2*(x4+x5) + 128) >> 8
		x4 = (r2*(x4-x5) + 128) >> 8

		s[0] = (x7 + x1) >> 8
		s[1] = (x3 + x2) >> 8
		s[2] = (x0 + x4) >> 8
		s[3] = (x8 + x6) >> 8
		s[4] = (x8 - x6) >> 8
		s[5] = (x0 - x4) >> 8
		s[6] = (x3 - x2) >> 8
		s[7] = (x7 - x1) >> 8
		for i := int32(0); i < 8; i++ {
			src[y8+i] = s[i]
		}
	}

	for x := int32(0); x < 8; x++ {

		s := make([]int32, 8)
		_ = s
		for i := int32(0); i < 8; i++ {
			s[i] = src[x+8*i]
		}

		y0 := (s[0] << 8) + 8192
		_ = y0
		y1 := s[4] << 8
		_ = y1
		y2 := s[6]
		_ = y2
		y3 := s[2]
		_ = y3
		y4 := s[1]
		_ = y4
		y5 := s[7]
		_ = y5
		y6 := s[5]
		_ = y6
		y7 := s[3]
		_ = y7
		var y8 int32 = w7*(y4+y5) + 4
		_ = y8
		y4 = (y8 + w1mw7*y4) >> 3
		y5 = (y8 - w1pw7*y5) >> 3
		y8 = w3*(y6+y7) + 4
		y6 = (y8 - w3mw5*y6) >> 3
		y7 = (y8 - w3pw5*y7) >> 3

		y8 = y0 + y1
		y0 -= y1
		y1 = w6*(y3+y2) + 4
		y2 = (y1 - w2pw6*y2) >> 3
		y3 = (y1 + w2mw6*y3) >> 3
		y1 = y4 + y6
		y4 -= y6
		y6 = y5 + y7
		y5 -= y7

		y7 = y8 + y3
		y8 -= y3
		y3 = y0 + y2
		y0 -= y2
		y2 = (r2*(y4+y5) + 128) >> 8
		y4 = (r2*(y4-y5) + 128) >> 8

		s[0] = (y7 + y1) >> 14
		s[1] = (y3 + y2) >> 14
		s[2] = (y0 + y4) >> 14
		s[3] = (y8 + y6) >> 14
		s[4] = (y8 - y6) >> 14
		s[5] = (y0 - y4) >> 14
		s[6] = (y3 - y2) >> 14
		s[7] = (y7 - y1) >> 14
		for i := int32(0); i < 8; i++ {
			src[x+8*i] = s[i]
		}
	}
}
