package bip39

import (
	"moxieout/crypto/pbkdf2"
	"moxieout/crypto/sha256"
	"moxieout/crypto/sha512"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

func EntropyToMnemonic(entropy []byte) (out []byte) {
	if int32(len(entropy)) != 16 {
		return
	}
	hash := sha256.Sum(entropy)
	_ = hash
	all := make([]byte, 17)
	_ = all
	copy(all, entropy)
	all[16] = hash[0]
	eng := English()
	_ = eng
	buf := make([]byte, 0)
	_ = buf
	for i := int32(0); i < 12; i++ {
		var bitPos int32 = i * 11
		_ = bitPos
		var byteIdx int32 = bitPos / 8
		_ = byteIdx
		bitOff := uint32(bitPos % 8)
		_ = bitOff
		var val uint32
		_ = val
		val = uint32(all[byteIdx]) << 16
		if byteIdx+1 < 17 {
			val |= uint32(all[byteIdx+1]) << 8
		}
		if byteIdx+2 < 17 {
			val |= uint32(all[byteIdx+2])
		}
		idx := (val << bitOff >> 13) & 0x7FF
		_ = idx
		w := []byte(eng[idx])
		_ = w
		var need int32 = int32(len(w))
		_ = need
		if i > 0 {
			need += 1
		}
		if int32(len(buf))+need > int32(cap(buf)) {
			var nc int32 = (int32(len(buf)) + need) * 2
			_ = nc
			nb := moxierun.Resize(make([]byte, 0, nc), int32(len(buf)))
			_ = nb
			copy(nb, buf)
			buf = nb
		}
		if i > 0 {
			buf = moxierun.Push(buf, ' ')
		}
		buf = moxierun.Push(buf, []byte(w)...)
	}
	out = buf
	return
}

func ValidateMnemonic(phrase []byte) (valid bool) {
	if int32(len(phrase)) == 0 {
		return
	}
	words := make([][]byte, 13)
	_ = words
	var n int32 = 0
	_ = n
	var start int32 = 0
	_ = start
	for i := int32(0); i <= int32(len(phrase)); i++ {
		if i == int32(len(phrase)) || phrase[i] == ' ' {
			if i > start {
				if n >= 13 {
					return
				}
				words[n] = phrase[start:i]
				n++
			}
			start = i + 1
		}
	}
	if n != 12 {
		return
	}
	eng := English()
	_ = eng
	indices := make([]uint32, 12)
	_ = indices
	for w := int32(0); w < 12; w++ {
		found := false
		_ = found
		for i := int32(0); i < 2048; i++ {
			if moxierun.BytesEqual([]byte(eng[i]), []byte(words[w])) {
				indices[w] = uint32(i)
				found = true
				break
			}
		}
		if !found {
			return
		}
	}

	all := make([]byte, 17)
	_ = all
	for w := int32(0); w < 12; w++ {
		idx := indices[w]
		_ = idx
		for bit := int32(0); bit < 11; bit++ {
			if (idx>>uint32(10-bit))&1 != 0 {
				var streamPos int32 = w*11 + bit
				_ = streamPos
				all[streamPos/8] |= 1 << uint32(7-(streamPos%8))
			}
		}
	}
	entropy := moxierun.Reslice(all, int32(0), int32(16))
	_ = entropy
	cs := all[16] >> 4
	_ = cs
	hash := sha256.Sum(entropy)
	_ = hash
	valid = (hash[0] >> 4) == cs
	return
}

func MnemonicToSeed(phrase []byte, passphrase []byte) (seed []byte) {

	salt := make([]byte, 8+int32(len(passphrase)))
	_ = salt
	copy(salt, moxierun.Lit("mnemonic"))
	mxutil.CopyAt(salt, 8, []byte(passphrase))
	dk, err := pbkdf2.Key(sha512.New, []byte(phrase), salt, 2048, 64)
	_ = dk
	_ = err
	if err != nil {
		return
	}
	seed = dk
	return
}
