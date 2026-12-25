package poly1305

import (
	"moxieout/crypto/subtle"
	"moxieout/moxierun"
)

var TagSize int32 = 16

func Sum(out []byte, m []byte, key []byte) {
	if int32(len(out)) < TagSize || int32(len(key)) != 32 {
		moxierun.Fatal(moxierun.Lit("poly1305: Sum needs a 16-byte output and a 32-byte key"))
	}
	h := New(key)
	_ = h
	h.Write(m)
	h.Sum(moxierun.Resize(out, 0))
}

func Verify(tag []byte, m []byte, key []byte) (out bool) {
	if int32(len(tag)) != TagSize {
		return false
	}
	tmp := make([]byte, TagSize)
	_ = tmp
	Sum(tmp, m, key)
	return subtle.ConstantTimeCompare(tmp, tag) == 1
}

func New(key []byte) (out *MAC) {
	if int32(len(key)) != 32 {
		moxierun.Fatal(moxierun.Lit("poly1305: New needs a 32-byte key"))
	}

	m := &MAC{mac: mac{macGeneric: newMACGeneric(key)}}
	_ = m
	return m
}

type MAC struct {
	mac
	finalized bool
}

func (h *MAC) Size() (out int32) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poly1305.(*MAC).Size called on nil"))
	}
	return TagSize
}

func (h *MAC) Write(p []byte) (n int32, err error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poly1305.(*MAC).Write called on nil"))
	}
	if h.finalized {
		moxierun.Fatal(moxierun.Lit("poly1305: write to MAC after Sum or Verify"))
	}
	return h.mac.Write(p)
}

func (h *MAC) Sum(b []byte) (out []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poly1305.(*MAC).Sum called on nil"))
	}
	tag := make([]byte, TagSize)
	_ = tag
	h.mac.Sum(tag)
	h.finalized = true
	return []byte(moxierun.Push(b, tag...))
}

func (h *MAC) Verify(expected []byte) (out bool) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poly1305.(*MAC).Verify called on nil"))
	}
	tag := make([]byte, TagSize)
	_ = tag
	h.mac.Sum(tag)
	h.finalized = true
	return subtle.ConstantTimeCompare(expected, tag) == 1
}

//mxtogo:generated stringer
func (v MAC) String() string {
	return string(moxierun.Render(v))
}
