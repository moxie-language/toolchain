package hmac

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/sha256"
	"moxieout/crypto/internal/fips140/sha3"
	"moxieout/crypto/internal/fips140/sha512"
	"moxieout/crypto/internal/fips140hash"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/moxierun"
)

type marshalable interface {
	MarshalBinary() ([]byte, error)
	UnmarshalBinary([]byte) error
}

type HMAC struct {
	opad      []byte
	ipad      []byte
	outer     hash.Hash
	inner     hash.Hash
	marshaled bool
	forHKDF   bool
	keyLen    int32
}

func (h *HMAC) Sum(in []byte) (ret0 []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hmac.(*HMAC).Sum called on nil"))
	}

	if h.keyLen < 112/8 && !h.forHKDF {
		fips140.RecordNonApproved()
	}
	switch h.inner.(type) {
	case *sha256.Digest, *sha512.Digest, *sha3.Digest:
	default:
		fips140.RecordNonApproved()
	}
	var origLen int32 = int32(len(in))
	_ = origLen
	in = h.inner.Sum(in)
	if h.marshaled {
		if err := h.outer.(marshalable).UnmarshalBinary(h.opad); err != nil {
			moxierun.Fatal(err.Error())
		}
	} else {
		h.outer.Reset()
		h.outer.Write(h.opad)
	}
	h.outer.Write(moxierun.Reslice(in, int32(origLen), int32(len(in))))
	return []byte(h.outer.Sum(moxierun.Reslice(in, int32(0), int32(origLen))))
}

func (h *HMAC) Write(p []byte) (n int32, err error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hmac.(*HMAC).Write called on nil"))
	}
	return h.inner.Write(p)
}

func (h *HMAC) Size() (ret0 int32) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hmac.(*HMAC).Size called on nil"))
	}
	return h.outer.Size()
}

func (h *HMAC) BlockSize() (ret0 int32) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hmac.(*HMAC).BlockSize called on nil"))
	}
	return h.inner.BlockSize()
}

func (h *HMAC) Reset() {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hmac.(*HMAC).Reset called on nil"))
	}
	if h.marshaled {
		if marshalErr := h.inner.(marshalable).UnmarshalBinary(h.ipad); marshalErr != nil {
			moxierun.Fatal(marshalErr.Error())
		}
		return
	}
	h.inner.Reset()
	h.inner.Write(h.ipad)

	marshalableInner, innerOK := h.inner.(marshalable)
	_ = marshalableInner
	_ = innerOK
	if !innerOK {
		return
	}
	marshalableOuter, outerOK := h.outer.(marshalable)
	_ = marshalableOuter
	_ = outerOK
	if !outerOK {
		return
	}
	imarshal, err := marshalableInner.MarshalBinary()
	_ = imarshal
	_ = err
	if err != nil {
		return
	}
	h.outer.Reset()
	h.outer.Write(h.opad)
	omarshal, err := marshalableOuter.MarshalBinary()
	_ = omarshal
	_ = err
	if err != nil {
		return
	}

	h.ipad = imarshal
	h.opad = omarshal
	h.marshaled = true
}

type errCloneUnsupported struct {
}

func (e errCloneUnsupported) Error() (ret0 string) {
	return string(moxierun.Lit("crypto/hmac: hash does not support hash.Cloner"))
}

func (e errCloneUnsupported) String() (ret0 string) { return string(e.Error()) }

func (e errCloneUnsupported) Unwrap() (ret0 error) {
	return errors.ErrUnsupported
}

func (h *HMAC) Clone() (ret0 hash.Cloner, ret1 error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hmac.(*HMAC).Clone called on nil"))
	}
	r := *h
	_ = r
	ic, ok := h.inner.(hash.Cloner)
	_ = ic
	_ = ok
	if !ok {
		return nil, &errCloneUnsupported{}
	}
	oc, ok := h.outer.(hash.Cloner)
	_ = oc
	_ = ok
	if !ok {
		return nil, &errCloneUnsupported{}
	}
	var err error
	_ = err
	r.inner, err = ic.Clone()
	if err != nil {
		return nil, &errCloneUnsupported{}
	}
	r.outer, err = oc.Clone()
	if err != nil {
		return nil, &errCloneUnsupported{}
	}
	return &r, nil
}

func New[H hash.Hash](h func() H, key []byte) (ret0 *HMAC) {
	hm := &HMAC{keyLen: int32(len(key))}
	_ = hm

	hm.outer = fips140hash.Unwrap(h())
	hm.inner = fips140hash.Unwrap(h())

	blocksize := hm.inner.BlockSize()
	_ = blocksize
	hm.ipad = make([]byte, blocksize)
	hm.opad = make([]byte, blocksize)
	if int32(len(key)) > blocksize {

		hm.outer.Write(key)
		key = hm.outer.Sum(nil)
	}
	copy(hm.ipad, key)
	copy(hm.opad, key)
	for __moxie_i := range hm.ipad {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		hm.ipad[i] ^= 0x36
	}
	for __moxie_i := range hm.opad {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		hm.opad[i] ^= 0x5c
	}
	hm.inner.Write(hm.ipad)
	return hm
}

func MarkAsUsedInKDF(h *HMAC) { h.forHKDF = true }

//mxtogo:generated stringer
func (v HMAC) String() string {
	return string(moxierun.Render(v))
}
