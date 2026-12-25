package des

import (
	"moxieout/internal/byteorder"
	"moxieout/moxierun"
)

func (c *desCipher) cryptBlock(dst []byte, src []byte, decrypt bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: des.(*desCipher).cryptBlock called on nil"))
	}
	b := byteorder.BEUint64(src)
	_ = b
	b = permuteInitialBlock(b)
	left, right := uint32(b>>32), uint32(b)
	_ = left
	_ = right
	left = (left << 1) | (left >> 31)
	right = (right << 1) | (right >> 31)
	if decrypt {
		for i := int32(0); i < 8; i++ {
			left, right = feistel(c.fbox, left, right, c.subkeys[15-2*i], c.subkeys[15-(2*i+1)])
		}
	} else {
		for i := int32(0); i < 8; i++ {
			left, right = feistel(c.fbox, left, right, c.subkeys[2*i], c.subkeys[2*i+1])
		}
	}
	left = (left << 31) | (left >> 1)
	right = (right << 31) | (right >> 1)
	preOutput := (uint64(right) << 32) | uint64(left)
	_ = preOutput
	byteorder.BEPutUint64(dst, permuteFinalBlock(preOutput))
}

func feistel(fbox [][]uint32, l uint32, r uint32, k0 uint64, k1 uint64) (lout uint32, rout uint32) {
	var t uint32
	_ = t
	t = r ^ uint32(k0>>32)
	l ^= fbox[7][t&0x3f] ^ fbox[5][(t>>8)&0x3f] ^ fbox[3][(t>>16)&0x3f] ^ fbox[1][(t>>24)&0x3f]
	t = ((r << 28) | (r >> 4)) ^ uint32(k0)
	l ^= fbox[6][(t)&0x3f] ^ fbox[4][(t>>8)&0x3f] ^ fbox[2][(t>>16)&0x3f] ^ fbox[0][(t>>24)&0x3f]
	t = l ^ uint32(k1>>32)
	r ^= fbox[7][t&0x3f] ^ fbox[5][(t>>8)&0x3f] ^ fbox[3][(t>>16)&0x3f] ^ fbox[1][(t>>24)&0x3f]
	t = ((l << 28) | (l >> 4)) ^ uint32(k1)
	r ^= fbox[6][(t)&0x3f] ^ fbox[4][(t>>8)&0x3f] ^ fbox[2][(t>>16)&0x3f] ^ fbox[0][(t>>24)&0x3f]
	return l, r
}

func initFeistelBox() (box [][]uint32) {

	fbox := make([][]uint32, 8)
	_ = fbox
	for s := int32(0); s < 8; s++ {
		fbox[s] = make([]uint32, 64)
	}
	sBoxes := _sBoxes()
	_ = sBoxes
	pf := _permutationFunction()
	_ = pf

	for s := int32(0); s < 8; s++ {
		for i := int32(0); i < 4; i++ {
			for j := int32(0); j < 16; j++ {
				f := uint64(sBoxes[s*64+i*16+j]) << (4 * (7 - uint32(s)))
				_ = f
				f = permuteBlock(f, pf)
				row := uint8(((i & 2) << 4) | i&1)
				_ = row
				col := uint8(j << 1)
				_ = col
				t := row | col
				_ = t
				f = (f << 1) | (f >> 31)
				fbox[s][t] = uint32(f)
			}
		}
	}
	return fbox
}

func permuteBlock(src uint64, permutation []uint8) (block uint64) {
	for __moxie_i, n := range permutation {
		_ = __moxie_i
		_ = n
		var position int32 = int32(__moxie_i)
		_ = position
		bit := (src >> n) & 1
		_ = bit
		block |= bit << uint32((int32(len(permutation))-1)-position)
	}
	return
}

func permuteInitialBlock(block uint64) (out uint64) {
	b1 := block >> 48
	_ = b1
	b2 := block << 48
	_ = b2
	block ^= b1 ^ b2 ^ b1<<48 ^ b2>>48
	b1 = block >> 32 & 0xff00ff
	b2 = (block & 0xff00ff00)
	block ^= b1<<32 ^ b2 ^ b1<<8 ^ b2<<24
	b1 = block & 0x0f0f00000f0f0000
	b2 = block & 0x0000f0f00000f0f0
	block ^= b1 ^ b2 ^ b1>>12 ^ b2<<12
	b1 = block & 0x3300330033003300
	b2 = block & 0x00cc00cc00cc00cc
	block ^= b1 ^ b2 ^ b1>>6 ^ b2<<6
	b1 = block & 0xaaaaaaaa55555555
	block ^= b1 ^ b1>>33 ^ b1<<33
	return block
}

func permuteFinalBlock(block uint64) (out uint64) {
	b1 := block & 0xaaaaaaaa55555555
	_ = b1
	block ^= b1 ^ b1>>33 ^ b1<<33
	b1 = block & 0x3300330033003300
	b2 := block & 0x00cc00cc00cc00cc
	_ = b2
	block ^= b1 ^ b2 ^ b1>>6 ^ b2<<6
	b1 = block & 0x0f0f00000f0f0000
	b2 = block & 0x0000f0f00000f0f0
	block ^= b1 ^ b2 ^ b1>>12 ^ b2<<12
	b1 = block >> 32 & 0xff00ff
	b2 = (block & 0xff00ff00)
	block ^= b1<<32 ^ b2 ^ b1<<8 ^ b2<<24
	b1 = block >> 48
	b2 = block << 48
	block ^= b1 ^ b2 ^ b1<<48 ^ b2>>48
	return block
}

func ksRotate(in uint32) (out []uint32) {
	out = make([]uint32, 16)
	last := in
	_ = last
	rot := _ksRotations()
	_ = rot
	for i := int32(0); i < 16; i++ {
		left := (last << (4 + rot[i])) >> 4
		_ = left
		right := (last << 4) >> (32 - rot[i])
		_ = right
		out[i] = left | right
		last = out[i]
	}
	return
}

func (c *desCipher) generateSubkeys(keyBytes []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: des.(*desCipher).generateSubkeys called on nil"))
	}
	if c.fbox == nil {
		c.fbox = initFeistelBox()
	}
	if c.subkeys == nil {
		c.subkeys = make([]uint64, 16)
	}
	key := byteorder.BEUint64(keyBytes)
	_ = key
	pc1 := _permutedChoice1()
	_ = pc1
	permutedKey := permuteBlock(key, pc1)
	_ = permutedKey
	leftRotations := ksRotate(uint32(permutedKey >> 28))
	_ = leftRotations
	rightRotations := ksRotate(uint32(permutedKey<<4) >> 4)
	_ = rightRotations
	pc2 := _permutedChoice2()
	_ = pc2

	var pc2Input uint64
	_ = pc2Input
	for i := int32(0); i < 16; i++ {
		pc2Input = uint64(leftRotations[i])<<28 | uint64(rightRotations[i])
		c.subkeys[i] = unpack(permuteBlock(pc2Input, pc2))
	}
}

func unpack(x uint64) (out uint64) {
	return ((x>>(6*1))&0xff)<<(8*0) | ((x>>(6*3))&0xff)<<(8*1) | ((x>>(6*5))&0xff)<<(8*2) | ((x>>(6*7))&0xff)<<(8*3) | ((x>>(6*0))&0xff)<<(8*4) | ((x>>(6*2))&0xff)<<(8*5) | ((x>>(6*4))&0xff)<<(8*6) | ((x>>(6*6))&0xff)<<(8*7)
}
