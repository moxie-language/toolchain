package jpeg

var fix_0_298631336 int32 = 2446

var fix_0_390180644 int32 = 3196

var fix_0_541196100 int32 = 4433

var fix_0_765366865 int32 = 6270

var fix_0_899976223 int32 = 7373

var fix_1_175875602 int32 = 9633

var fix_1_501321110 int32 = 12299

var fix_1_847759065 int32 = 15137

var fix_1_961570560 int32 = 16069

var fix_2_053119869 int32 = 16819

var fix_2_562915447 int32 = 20995

var fix_3_072711026 int32 = 25172

var constBits int32 = 13

var pass1Bits int32 = 2

var centerJSample int32 = 128

func fdct(b block) {

	for y := int32(0); y < 8; y++ {
		var y8 int32 = y * 8
		_ = y8

		s := make([]int32, 8)
		_ = s
		for i := int32(0); i < 8; i++ {
			s[i] = b[y8+i]
		}
		x0 := s[0]
		_ = x0
		x1 := s[1]
		_ = x1
		x2 := s[2]
		_ = x2
		x3 := s[3]
		_ = x3
		x4 := s[4]
		_ = x4
		x5 := s[5]
		_ = x5
		x6 := s[6]
		_ = x6
		x7 := s[7]
		_ = x7
		tmp0 := x0 + x7
		_ = tmp0
		tmp1 := x1 + x6
		_ = tmp1
		tmp2 := x2 + x5
		_ = tmp2
		tmp3 := x3 + x4
		_ = tmp3
		tmp10 := tmp0 + tmp3
		_ = tmp10
		tmp12 := tmp0 - tmp3
		_ = tmp12
		tmp11 := tmp1 + tmp2
		_ = tmp11
		tmp13 := tmp1 - tmp2
		_ = tmp13
		tmp0 = x0 - x7
		tmp1 = x1 - x6
		tmp2 = x2 - x5
		tmp3 = x3 - x4
		s[0] = (tmp10 + tmp11 - 8*centerJSample) << pass1Bits
		s[4] = (tmp10 - tmp11) << pass1Bits
		z1 := (tmp12 + tmp13) * fix_0_541196100
		_ = z1
		z1 += 1 << (constBits - pass1Bits - 1)
		s[2] = (z1 + tmp12*fix_0_765366865) >> (constBits - pass1Bits)
		s[6] = (z1 - tmp13*fix_1_847759065) >> (constBits - pass1Bits)
		tmp10 = tmp0 + tmp3
		tmp11 = tmp1 + tmp2
		tmp12 = tmp0 + tmp2
		tmp13 = tmp1 + tmp3
		z1 = (tmp12 + tmp13) * fix_1_175875602
		z1 += 1 << (constBits - pass1Bits - 1)
		tmp0 *= fix_1_501321110
		tmp1 *= fix_3_072711026
		tmp2 *= fix_2_053119869
		tmp3 *= fix_0_298631336
		tmp10 *= -fix_0_899976223
		tmp11 *= -fix_2_562915447
		tmp12 *= -fix_0_390180644
		tmp13 *= -fix_1_961570560
		tmp12 += z1
		tmp13 += z1
		s[1] = (tmp0 + tmp10 + tmp12) >> (constBits - pass1Bits)
		s[3] = (tmp1 + tmp11 + tmp13) >> (constBits - pass1Bits)
		s[5] = (tmp2 + tmp11 + tmp12) >> (constBits - pass1Bits)
		s[7] = (tmp3 + tmp10 + tmp13) >> (constBits - pass1Bits)
		for i := int32(0); i < 8; i++ {
			b[y8+i] = s[i]
		}
	}

	for x := int32(0); x < 8; x++ {
		tmp0 := b[0*8+x] + b[7*8+x]
		_ = tmp0
		tmp1 := b[1*8+x] + b[6*8+x]
		_ = tmp1
		tmp2 := b[2*8+x] + b[5*8+x]
		_ = tmp2
		tmp3 := b[3*8+x] + b[4*8+x]
		_ = tmp3
		tmp10 := tmp0 + tmp3 + 1<<(pass1Bits-1)
		_ = tmp10
		tmp12 := tmp0 - tmp3
		_ = tmp12
		tmp11 := tmp1 + tmp2
		_ = tmp11
		tmp13 := tmp1 - tmp2
		_ = tmp13
		tmp0 = b[0*8+x] - b[7*8+x]
		tmp1 = b[1*8+x] - b[6*8+x]
		tmp2 = b[2*8+x] - b[5*8+x]
		tmp3 = b[3*8+x] - b[4*8+x]
		b[0*8+x] = (tmp10 + tmp11) >> pass1Bits
		b[4*8+x] = (tmp10 - tmp11) >> pass1Bits
		z1 := (tmp12 + tmp13) * fix_0_541196100
		_ = z1
		z1 += 1 << (constBits + pass1Bits - 1)
		b[2*8+x] = (z1 + tmp12*fix_0_765366865) >> (constBits + pass1Bits)
		b[6*8+x] = (z1 - tmp13*fix_1_847759065) >> (constBits + pass1Bits)
		tmp10 = tmp0 + tmp3
		tmp11 = tmp1 + tmp2
		tmp12 = tmp0 + tmp2
		tmp13 = tmp1 + tmp3
		z1 = (tmp12 + tmp13) * fix_1_175875602
		z1 += 1 << (constBits + pass1Bits - 1)
		tmp0 *= fix_1_501321110
		tmp1 *= fix_3_072711026
		tmp2 *= fix_2_053119869
		tmp3 *= fix_0_298631336
		tmp10 *= -fix_0_899976223
		tmp11 *= -fix_2_562915447
		tmp12 *= -fix_0_390180644
		tmp13 *= -fix_1_961570560
		tmp12 += z1
		tmp13 += z1
		b[1*8+x] = (tmp0 + tmp10 + tmp12) >> (constBits + pass1Bits)
		b[3*8+x] = (tmp1 + tmp11 + tmp13) >> (constBits + pass1Bits)
		b[5*8+x] = (tmp2 + tmp11 + tmp12) >> (constBits + pass1Bits)
		b[7*8+x] = (tmp3 + tmp10 + tmp13) >> (constBits + pass1Bits)
	}
}
