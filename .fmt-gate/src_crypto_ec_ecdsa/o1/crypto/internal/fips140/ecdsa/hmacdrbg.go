package ecdsa

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/hmac"
	"moxieout/hash"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type hmacDRBG[H hash.Hash] struct {
	hfunc         func() H
	hK            *hmac.HMAC
	V             []byte
	reseedCounter uint64
}

var reseedInterval uint64 = 1 << 48

var maxRequestSize int32 = (1 << 19) / 8

type nonceSource interface {
	Generate(out []byte)
}

func (d *hmacDRBG[H]) newHMAC(key []byte) (ret0 *hmac.HMAC) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*hmacDRBG[H]).newHMAC called on nil"))
	}
	return hmac.New(d.hfunc, key)
}

func newDRBG[H hash.Hash](hfunc func() H, entropy []byte, nonce []byte, plain []byte, blocks [][]byte) (ret0 *hmacDRBG[H]) {

	fips140.RecordApproved()
	d := &hmacDRBG[H]{hfunc: hfunc}
	_ = d
	size := hfunc().Size()
	_ = size

	K := make([]byte, size)
	_ = K

	d.V = bytes.Repeat([]byte{0x01}, size)

	h := hmac.New(hfunc, K)
	_ = h
	h.Write(d.V)
	h.Write([]byte{0x00})
	h.Write(entropy)
	h.Write(nonce)
	if blocks != nil {
		var l int32 = int32(len(d.V)) + 1 + int32(len(entropy)) + int32(len(nonce))
		_ = l
		for _, b := range blocks {
			_ = b
			pad000(h, l)
			h.Write(b)
			l = int32(len(b))
		}
	} else {
		h.Write(plain)
	}
	K = h.Sum(moxierun.Resize(K, 0))

	h = hmac.New(hfunc, K)
	h.Write(d.V)
	d.V = h.Sum(moxierun.Resize(d.V, 0))

	h.Reset()
	h.Write(d.V)
	h.Write([]byte{0x01})
	h.Write(entropy)
	h.Write(nonce)
	if blocks != nil {
		var l int32 = int32(len(d.V)) + 1 + int32(len(entropy)) + int32(len(nonce))
		_ = l
		for _, b := range blocks {
			_ = b
			pad000(h, l)
			h.Write(b)
			l = int32(len(b))
		}
	} else {
		h.Write(plain)
	}
	K = h.Sum(moxierun.Resize(K, 0))

	h = hmac.New(hfunc, K)
	h.Write(d.V)
	d.V = h.Sum(moxierun.Resize(d.V, 0))
	d.hK = h
	d.reseedCounter = 1
	return d
}

func TestingOnlyNewDRBG[H hash.Hash](hfunc func() H, entropy []byte, nonce []byte, s []byte) (ret0 *hmacDRBG[H]) {
	return newDRBG(hfunc, entropy, nonce, s, nil)
}

func pad000(h *hmac.HMAC, writtenSoFar int32) {
	blockSize := h.BlockSize()
	_ = blockSize
	if rem := writtenSoFar % blockSize; rem != 0 {
		h.Write(make([]byte, blockSize-rem))
	}
}

func (d *hmacDRBG[H]) Generate(out []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*hmacDRBG[H]).Generate called on nil"))
	}

	fips140.RecordApproved()
	if int32(len(out)) > maxRequestSize {
		moxierun.Fatal(moxierun.Lit("ecdsa: internal error: request size exceeds maximum"))
	}
	if d.reseedCounter > reseedInterval {
		moxierun.Fatal(moxierun.Lit("ecdsa: reseed interval exceeded"))
	}
	var tlen int32 = 0
	_ = tlen
	for tlen < int32(len(out)) {

		d.hK.Reset()
		d.hK.Write(d.V)
		d.V = d.hK.Sum(moxierun.Resize(d.V, 0))
		tlen += mxutil.CopyAt(out, tlen, d.V)
	}

	d.hK.Reset()
	d.hK.Write(d.V)
	d.hK.Write([]byte{0x00})
	K := d.hK.Sum(nil)
	_ = K

	d.hK = d.newHMAC(K)
	d.hK.Write(d.V)
	d.V = d.hK.Sum(moxierun.Resize(d.V, 0))
	d.reseedCounter++
}
