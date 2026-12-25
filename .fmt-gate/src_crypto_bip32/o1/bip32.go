package bip32

import (
	"moxieout/crypto/hmac"
	"moxieout/crypto/secp256k1"
	"moxieout/crypto/sha512"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

var HardenedBit = uint32(0x80000000)

var masterKey = moxierun.Lit("Bitcoin seed")

func DeriveChild(parentKey []byte, chainCode []byte, index uint32) (childKey []byte, childChain []byte) {
	if int32(len(parentKey)) != 32 || int32(len(chainCode)) != 32 {
		return nil, nil
	}
	data := make([]byte, 37)
	_ = data
	if index&HardenedBit != 0 {
		data[0] = 0x00
		mxutil.CopyAt(data, 1, parentKey)
	} else {
		cpk, okVal := secp256k1.CompressedPubKey(parentKey)
		_ = cpk
		_ = okVal
		if !okVal {
			return nil, nil
		}
		copy(data, cpk)
	}
	data[33] = byte(index >> 24)
	data[34] = byte(index >> 16)
	data[35] = byte(index >> 8)
	data[36] = byte(index)
	mac := hmac.New(sha512.New, chainCode)
	_ = mac
	mac.Write(data)
	result := mac.Sum(nil)
	_ = result
	if int32(len(result)) != 64 {
		return nil, nil
	}
	il := moxierun.Reslice(result, int32(0), int32(32))
	_ = il
	childChain = moxierun.Reslice(result, int32(32), int32(len(result)))
	r, ok := secp256k1.ScalarAddModN(parentKey, il)
	_ = r
	_ = ok
	if !ok {
		return nil, nil
	}
	childKey = r
	return []byte(childKey), []byte(childChain)
}

func DerivePath(seed []byte, path []uint32) (key []byte, chain []byte) {
	mac := hmac.New(sha512.New, masterKey)
	_ = mac
	mac.Write(seed)
	master := mac.Sum(nil)
	_ = master
	if int32(len(master)) != 64 {
		return nil, nil
	}
	key = moxierun.Reslice(master, int32(0), int32(32))
	chain = moxierun.Reslice(master, int32(32), int32(len(master)))
	for _, idx := range path {
		_ = idx
		key, chain = DeriveChild(key, chain, idx)
		if moxierun.BytesEqual(key, nil) {
			return nil, nil
		}
	}
	return []byte(key), []byte(chain)
}

func NostrPath(account int32) (path []uint32) {
	path = []uint32{44 | HardenedBit, 1237 | HardenedBit, uint32(account) | HardenedBit, 0, 0}
	return
}
