package secp256k1

import (
	"moxieout/bytes"
	"moxieout/hash"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"

	"moxieout/crypto/sha256"
)

func _singleZero() (b []byte)      { return []byte([]byte{0x00}) }
func _zeroInitializer() (b []byte) { return []byte(bytes.Repeat([]byte{0x00}, sha256.BlockSize)) }
func _singleOne() (b []byte)       { return []byte([]byte{0x01}) }
func _oneInitializer() (b []byte)  { return []byte(bytes.Repeat([]byte{0x01}, sha256.Size)) }

type hmacsha256 struct {
	inner hash.Hash
	outer hash.Hash

	ipad []byte
	opad []byte
}

func (h *hmacsha256) Write(p []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*hmacsha256).Write called on nil"))
	}
	h.inner.Write(p)
}

func (h *hmacsha256) initKey(key []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*hmacsha256).initKey called on nil"))
	}

	if int32(len(key)) > sha256.BlockSize {
		h.outer.Write(key)
		key = h.outer.Sum(nil)
	}
	copy(h.ipad, key)
	copy(h.opad, key)
	for __moxie_i := range h.ipad {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		h.ipad[i] ^= 0x36
	}
	for __moxie_i := range h.opad {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		h.opad[i] ^= 0x5c
	}
	h.inner.Write(h.ipad)
}

func (h *hmacsha256) ResetKey(key []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*hmacsha256).ResetKey called on nil"))
	}
	h.inner.Reset()
	h.outer.Reset()
	copy(h.ipad, _zeroInitializer())
	copy(h.opad, _zeroInitializer())
	h.initKey(key)
}

func (h *hmacsha256) Reset() {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*hmacsha256).Reset called on nil"))
	}
	h.inner.Reset()
	h.inner.Write(h.ipad)
}

func (h *hmacsha256) Sum() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*hmacsha256).Sum called on nil"))
	}
	h.outer.Reset()
	h.outer.Write(h.opad)
	h.outer.Write(h.inner.Sum(nil))
	return []byte(h.outer.Sum(nil))
}

func newHMACSHA256(key []byte) (out *hmacsha256) {
	h := &hmacsha256{ipad: make([]byte, sha256.BlockSize), opad: make([]byte, sha256.BlockSize)}
	_ = h
	h.inner = sha256.New()
	h.outer = sha256.New()
	h.initKey(key)
	return h
}

func NonceRFC6979(secKey []byte, digest []byte, extra []byte, version []byte,
	extraIterations uint32) (out *ModNScalar) {

	var (
		secKeyLen  int32 = 32
		hashLen    int32 = 32
		extraLen   int32 = 32
		versionLen int32 = 16
	)
	_ = secKeyLen
	_ = hashLen
	_ = extraLen
	_ = versionLen

	keyBuf := make([]byte, secKeyLen+hashLen+extraLen+versionLen)
	_ = keyBuf

	if int32(len(secKey)) > secKeyLen {
		secKey = moxierun.Resize(secKey, secKeyLen)
	}
	if int32(len(digest)) > hashLen {
		digest = moxierun.Resize(digest, hashLen)
	}
	var offset int32 = secKeyLen - int32(len(secKey))
	_ = offset
	offset += mxutil.CopyAt(keyBuf, offset, secKey)
	offset += hashLen - int32(len(digest))
	offset += mxutil.CopyAt(moxierun.Reslice(keyBuf, int32(0), int32(len(keyBuf))), offset, digest)
	if int32(len(extra)) == extraLen {
		offset += mxutil.CopyAt(moxierun.Reslice(keyBuf, int32(0), int32(len(keyBuf))), offset, extra)
		if int32(len(version)) == versionLen {
			offset += mxutil.CopyAt(moxierun.Reslice(keyBuf, int32(0), int32(len(keyBuf))), offset, version)
		}
	} else if int32(len(version)) == versionLen {

		offset += secKeyLen
		offset += mxutil.CopyAt(moxierun.Reslice(keyBuf, int32(0), int32(len(keyBuf))), offset, version)
	}
	key := moxierun.Reslice(keyBuf, int32(0), int32(offset))
	_ = key

	v := _oneInitializer()
	_ = v

	k := moxierun.Reslice(_zeroInitializer(), int32(0), int32(hashLen))
	_ = k

	hasher := newHMACSHA256(k)
	_ = hasher
	hasher.Write(_oneInitializer())
	zb := _singleZero()
	_ = zb
	hasher.Write(zb)
	hasher.Write(key)
	k = hasher.Sum()

	hasher.ResetKey(k)
	hasher.Write(v)
	v = hasher.Sum()

	hasher.Reset()
	hasher.Write(v)
	ob := _singleOne()
	_ = ob
	hasher.Write(ob)
	hasher.Write(key)
	k = hasher.Sum()

	hasher.ResetKey(k)
	hasher.Write(v)
	v = hasher.Sum()

	var generated uint32
	_ = generated
	for {

		hasher.Reset()
		hasher.Write(v)
		v = hasher.Sum()

		var secret ModNScalar
		_ = secret
		overflow := secret.SetByteSlice(v)
		_ = overflow
		if !overflow && !secret.IsZero() {
			generated++
			if generated > extraIterations {
				return &secret
			}
		}

		hasher.Reset()
		hasher.Write(v)
		hasher.Write(zb)
		k = hasher.Sum()

		hasher.ResetKey(k)
		hasher.Write(v)
		v = hasher.Sum()
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v hmacsha256) String() string {
	return string(moxierun.Render(v))
}
