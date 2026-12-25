package secp256k1

import "moxieout/moxierun"

type Fe []uint64

func _feZero() (r Fe) {
	r = make(Fe, 4)
	return
}

func _feOne() (r Fe) {
	r = make(Fe, 4)
	r[0] = 1
	return
}

var feP Fe

func init() {
	feP = Fe{0xFFFFFFFEFFFFFC2F, 0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF}
}

func feAdd(a Fe, b Fe) (r Fe) {
	r = make(Fe, 4)
	var carry uint64
	_ = carry
	r[0], carry = addWithCarry(a[0], b[0], 0)
	r[1], carry = addWithCarry(a[1], b[1], carry)
	r[2], carry = addWithCarry(a[2], b[2], carry)
	r[3], carry = addWithCarry(a[3], b[3], carry)
	r = feReduce(r, carry)
	return
}

func feSub(a Fe, b Fe) (r Fe) {
	r = make(Fe, 4)
	var borrow uint64
	_ = borrow
	r[0], borrow = subWithBorrow(a[0], b[0], 0)
	r[1], borrow = subWithBorrow(a[1], b[1], borrow)
	r[2], borrow = subWithBorrow(a[2], b[2], borrow)
	r[3], borrow = subWithBorrow(a[3], b[3], borrow)
	if borrow != 0 {
		var c uint64
		_ = c
		r[0], c = addWithCarry(r[0], feP[0], 0)
		r[1], c = addWithCarry(r[1], feP[1], c)
		r[2], c = addWithCarry(r[2], feP[2], c)
		r[3], _ = addWithCarry(r[3], feP[3], c)
	}
	return
}

func feNeg(a Fe) (r Fe) {
	r = make(Fe, 4)
	if moxierun.SliceEqual(a, _feZero()) {
		return
	}
	r = feSub(feP, a)
	return
}

func feMul(a Fe, b Fe) (r Fe) {
	r = make(Fe, 4)
	t := make([]uint64, 8)
	_ = t
	for i := int32(0); i < 4; i++ {
		var carry uint64
		_ = carry
		for j := int32(0); j < 4; j++ {
			hi, lo := mul64(a[i], b[j])
			_ = hi
			_ = lo
			lo, c1 := addWithCarry(lo, t[i+j], 0)
			_ = lo
			_ = c1
			hi += c1
			lo, c2 := addWithCarry(lo, carry, 0)
			_ = lo
			_ = c2
			hi += c2
			t[i+j] = lo
			carry = hi
		}
		t[i+4] = carry
	}
	r = feReduceFull(t)
	return
}

func feSqr(a Fe) (r Fe) {
	r = make(Fe, 4)
	r = feMul(a, a)
	return
}

func feInv(a Fe) (r Fe) {
	r = make(Fe, 4)
	pm2 := Fe{0xFFFFFFFEFFFFFC2D, 0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF}
	_ = pm2
	r = feExp(a, pm2)
	return
}

func feExp(base Fe, exp Fe) (r Fe) {
	r = make(Fe, 4)
	r = _feOne()
	b := base
	_ = b
	for i := int32(0); i < 4; i++ {
		w := exp[i]
		_ = w
		for bit := int32(0); bit < 64; bit++ {
			if w&1 == 1 {
				r = feMul(r, b)
			}
			b = feSqr(b)
			w >>= 1
		}
	}
	return
}

func feSqrt(a Fe) (r Fe, ok bool) {
	r = make(Fe, 4)
	exp := Fe{0xFFFFFFFFBFFFFF0C, 0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0x3FFFFFFFFFFFFFFF}
	_ = exp
	r = feExp(a, exp)
	check := feSqr(r)
	_ = check
	if moxierun.SliceEqual(check, a) {
		ok = true
		return r, ok
	}
	return r, ok
}

func feFromBytes(b []byte) (r Fe) {
	r = make(Fe, 4)
	if int32(len(b)) < 32 {
		return
	}
	r[3] = beUint64(moxierun.Reslice(b, int32(0), int32(8)))
	r[2] = beUint64(moxierun.Reslice(b, int32(8), int32(16)))
	r[1] = beUint64(moxierun.Reslice(b, int32(16), int32(24)))
	r[0] = beUint64(moxierun.Reslice(b, int32(24), int32(32)))
	return
}

func feToBytes(a Fe) (b []byte) {
	b = make([]byte, 32)
	putBeUint64(b, 0, a[3])
	putBeUint64(b, 8, a[2])
	putBeUint64(b, 16, a[1])
	putBeUint64(b, 24, a[0])
	return
}

func feIsZero(a Fe) (z bool) {
	z = moxierun.SliceEqual(a, _feZero())
	return
}

func feIsEven(a Fe) (e bool) {
	e = a[0]&1 == 0
	return
}

func feCmp(a Fe, b Fe) (c int32) {
	for i := int32(3); i >= 0; i-- {
		if a[i] < b[i] {
			c = -1
			return
		}
		if a[i] > b[i] {
			c = 1
			return
		}
	}
	return
}

func feReduce(r Fe, carry uint64) (res Fe) {
	res = make(Fe, 4)
	if carry != 0 || feCmp(r, feP) >= 0 {
		var borrow uint64
		_ = borrow
		res[0], borrow = subWithBorrow(r[0], feP[0], 0)
		res[1], borrow = subWithBorrow(r[1], feP[1], borrow)
		res[2], borrow = subWithBorrow(r[2], feP[2], borrow)
		res[3], _ = subWithBorrow(r[3], feP[3], borrow)
	} else {
		res = r
	}
	return
}

func feReduceFull(t []uint64) (r Fe) {
	r = make(Fe, 4)
	var c uint64 = 0x1000003D1
	_ = c
	var carry uint64
	_ = carry
	for i := int32(0); i < 4; i++ {
		hi, lo := mul64(t[i+4], c)
		_ = hi
		_ = lo
		lo, c1 := addWithCarry(lo, t[i], 0)
		_ = lo
		_ = c1
		hi += c1
		lo, c2 := addWithCarry(lo, carry, 0)
		_ = lo
		_ = c2
		hi += c2
		r[i] = lo
		carry = hi
	}
	if carry != 0 {
		hi, lo := mul64(carry, c)
		_ = hi
		_ = lo
		_ = hi
		var c3 uint64
		_ = c3
		r[0], c3 = addWithCarry(r[0], lo, 0)
		r[1], c3 = addWithCarry(r[1], hi, c3)
		r[2], c3 = addWithCarry(r[2], 0, c3)
		r[3], _ = addWithCarry(r[3], 0, c3)
	}
	if feCmp(r, feP) >= 0 {
		var borrow uint64
		_ = borrow
		r[0], borrow = subWithBorrow(r[0], feP[0], 0)
		r[1], borrow = subWithBorrow(r[1], feP[1], borrow)
		r[2], borrow = subWithBorrow(r[2], feP[2], borrow)
		r[3], _ = subWithBorrow(r[3], feP[3], borrow)
	}
	return
}

func addWithCarry(a uint64, b uint64, carry uint64) (sum uint64, c uint64) {
	sum = a + b + carry
	if sum < a || (sum == a && (b|carry) != 0) {
		c = 1
	}
	return sum, c
}

func subWithBorrow(a uint64, b uint64, borrow uint64) (diff uint64, c uint64) {
	diff = a - b - borrow
	if a < b+borrow || (borrow != 0 && b == 0xFFFFFFFFFFFFFFFF) {
		c = 1
	}
	return diff, c
}

func mul64(a uint64, b uint64) (hi uint64, lo uint64) {
	aHi := a >> 32
	_ = aHi
	aLo := a & 0xFFFFFFFF
	_ = aLo
	bHi := b >> 32
	_ = bHi
	bLo := b & 0xFFFFFFFF
	_ = bLo
	ll := aLo * bLo
	_ = ll
	hl := aHi * bLo
	_ = hl
	lh := aLo * bHi
	_ = lh
	hh := aHi * bHi
	_ = hh
	mid := hl + (ll >> 32)
	_ = mid
	if mid < hl {
		hh += 1 << 32
	}
	mid2 := mid + lh
	_ = mid2
	if mid2 < mid {
		hh += 1 << 32
	}
	lo = (mid2 << 32) | (ll & 0xFFFFFFFF)
	hi = hh + (mid2 >> 32)
	return hi, lo
}

func beUint64(b []byte) (v uint64) {
	v = uint64(b[0])<<56 | uint64(b[1])<<48 | uint64(b[2])<<40 | uint64(b[3])<<32 | uint64(b[4])<<24 | uint64(b[5])<<16 | uint64(b[6])<<8 | uint64(b[7])
	return
}

func putBeUint64(b []byte, off int32, v uint64) {
	b[off+0] = byte(v >> 56)
	b[off+1] = byte(v >> 48)
	b[off+2] = byte(v >> 40)
	b[off+3] = byte(v >> 32)
	b[off+4] = byte(v >> 24)
	b[off+5] = byte(v >> 16)
	b[off+6] = byte(v >> 8)
	b[off+7] = byte(v)
}

func putLeUint64(b []byte, off int32, v uint64) {
	b[off+0] = byte(v)
	b[off+1] = byte(v >> 8)
	b[off+2] = byte(v >> 16)
	b[off+3] = byte(v >> 24)
	b[off+4] = byte(v >> 32)
	b[off+5] = byte(v >> 40)
	b[off+6] = byte(v >> 48)
	b[off+7] = byte(v >> 56)
}

func feToLEBytes(a Fe) (b []byte) {
	b = make([]byte, 32)
	putLeUint64(b, 0, a[0])
	putLeUint64(b, 8, a[1])
	putLeUint64(b, 16, a[2])
	putLeUint64(b, 24, a[3])
	return
}

func feCondSelect(a Fe, b Fe, cond int32) (r Fe) {
	r = make(Fe, 4)
	mask := uint64(-int64(cond))
	_ = mask
	r[0] = a[0] ^ (mask & (a[0] ^ b[0]))
	r[1] = a[1] ^ (mask & (a[1] ^ b[1]))
	r[2] = a[2] ^ (mask & (a[2] ^ b[2]))
	r[3] = a[3] ^ (mask & (a[3] ^ b[3]))
	return
}

func feCondNeg(a Fe, cond int32) (r Fe) {
	r = make(Fe, 4)
	r = feCondSelect(a, feNeg(a), cond)
	return
}

func ctIsZeroFe(a Fe) (z int32) {
	v := a[0] | a[1] | a[2] | a[3]
	_ = v
	v |= v >> 32
	v |= v >> 16
	v |= v >> 8
	v |= v >> 4
	v |= v >> 2
	v |= v >> 1
	z = int32(1 ^ (v & 1))
	return
}
