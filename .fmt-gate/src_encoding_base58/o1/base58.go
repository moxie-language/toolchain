package base58

import (
	"moxieout/math/big"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

//go:generate go run genalphabet.go
func _bigRadix() (out []*big.Int) {
	r10 := big.NewInt(58 * 58 * 58 * 58 * 58 * 58 * 58 * 58 * 58 * 58)
	_ = r10
	return []*big.Int{big.NewInt(0), big.NewInt(58), big.NewInt(58 * 58), big.NewInt(58 * 58 * 58), big.NewInt(58 * 58 * 58 * 58), big.NewInt(58 * 58 * 58 * 58 * 58), big.NewInt(58 * 58 * 58 * 58 * 58 * 58), big.NewInt(58 * 58 * 58 * 58 * 58 * 58 * 58), big.NewInt(58 * 58 * 58 * 58 * 58 * 58 * 58 * 58), big.NewInt(58 * 58 * 58 * 58 * 58 * 58 * 58 * 58 * 58), r10}
}

func Decode(b []byte) (out []byte) {
	answer := big.NewInt(0)
	_ = answer
	scratch := &big.Int{}
	_ = scratch

	b58 := _b58()
	_ = b58
	bigRadix := _bigRadix()
	_ = bigRadix
	for t := []byte(b); int32(len(t)) > 0; {
		var n int32 = int32(len(t))
		_ = n
		if n > 10 {
			n = 10
		}
		total := uint64(0)
		_ = total
		for _, v := range t[:n] {
			_ = v
			if v > 255 {
				return moxierun.Lit("")
			}
			tmp := b58[v]
			_ = tmp
			if tmp == 255 {
				return moxierun.Lit("")
			}
			total = total*58 + uint64(tmp)
		}
		answer.Mul(answer, bigRadix[n])
		scratch.SetUint64(total)
		answer.Add(answer, scratch)
		t = []byte(t[n:])
	}
	tmpval := answer.Bytes()
	_ = tmpval
	var numZeros int32
	_ = numZeros
	for numZeros = 0; numZeros < int32(len(b)); numZeros++ {
		if b[numZeros] != alphabetIdx0 {
			break
		}
	}
	flen := numZeros + int32(len(tmpval))
	_ = flen
	val := make([]byte, flen)
	_ = val
	mxutil.CopyAt(val, numZeros, tmpval)
	return []byte(val)
}

func Encode(b []byte) (out []byte) {
	x := &big.Int{}
	_ = x
	x.SetBytes(b)

	maxlen := int32(float64(int32(len(b)))*1.365658237309761) + 1
	_ = maxlen
	answer := make([]byte, 0, maxlen)
	_ = answer
	mod := &big.Int{}
	_ = mod
	radix10 := _bigRadix()[10]
	_ = radix10
	for x.Sign() > 0 {

		_, mod = x.DivMod(x, radix10)
		if x.Sign() == 0 {

			m := mod.Int64()
			_ = m
			for m > 0 {
				answer = moxierun.Push(answer, Ciphers[m%58])
				m /= 58
			}
		} else {
			m := mod.Int64()
			_ = m
			for i := int32(0); i < 10; i++ {
				answer = moxierun.Push(answer, Ciphers[m%58])
				m /= 58
			}
		}
	}

	for _, i := range b {
		_ = i
		if i != 0 {
			break
		}
		answer = moxierun.Push(answer, alphabetIdx0)
	}
	var alen int32 = int32(len(answer))
	_ = alen
	for i := int32(0); i < alen/2; i++ {
		answer[i], answer[alen-1-i] = answer[alen-1-i], answer[i]
	}
	return []byte(answer)
}
