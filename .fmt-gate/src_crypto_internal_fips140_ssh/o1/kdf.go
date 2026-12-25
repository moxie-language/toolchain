package ssh

import (
	"moxieout/hash"
	"moxieout/moxierun"
)

type Direction struct {
	ivTag     []byte
	keyTag    []byte
	macKeyTag []byte
}

func ServerKeys() (ret0 Direction) {
	return Direction{[]byte{'B'}, []byte{'D'}, []byte{'F'}}
}

func ClientKeys() (ret0 Direction) {
	return Direction{[]byte{'A'}, []byte{'C'}, []byte{'E'}}
}

func Keys[Hash hash.Hash](hfn func() Hash, d Direction, K []byte, H []byte, sessionID []byte, ivKeyLen int32, keyLen int32, macKeyLen int32) (ivKey []byte, key []byte, macKey []byte) {
	h := hfn()
	_ = h
	generateKeyMaterial := func(tag []byte, length int32) []byte {
		var km []byte
		_ = km
		for int32(len(km)) < length {
			h.Reset()
			h.Write(K)
			h.Write(H)
			if int32(len(km)) == 0 {
				h.Write(tag)
				h.Write(sessionID)
			} else {
				h.Write(km)
			}
			km = h.Sum(km)
		}
		return moxierun.Reslice(km, int32(0), int32(length))
	}
	_ = generateKeyMaterial
	ivKey = generateKeyMaterial(d.ivTag, ivKeyLen)
	key = generateKeyMaterial(d.keyTag, keyLen)
	macKey = generateKeyMaterial(d.macKeyTag, macKeyLen)
	return ivKey, key, macKey
}

//mxtogo:generated stringer
func (v Direction) String() string {
	return string(moxierun.Render(v))
}
