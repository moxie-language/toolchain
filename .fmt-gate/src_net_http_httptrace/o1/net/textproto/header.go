package textproto

import "moxieout/moxierun"

type MIMEHeader map[string][][]byte

func (h *MIMEHeader) Add(key []byte, value []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*MIMEHeader).Add called on nil"))
	}
	key = []byte(CanonicalMIMEHeaderKey(key))
	(*h)[string(key)] = moxierun.Push((*h)[string(key)], value)
}

func (h *MIMEHeader) Set(key []byte, value []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*MIMEHeader).Set called on nil"))
	}
	(*h)[string(CanonicalMIMEHeaderKey(key))] = [][]byte{value}
}

func (h *MIMEHeader) Get(key []byte) (rb []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*MIMEHeader).Get called on nil"))
	}
	if (*h) == nil {
		return moxierun.Lit("")
	}
	v := (*h)[string(CanonicalMIMEHeaderKey(key))]
	_ = v
	if int32(len(v)) == 0 {
		return moxierun.Lit("")
	}
	return []byte(v[0])
}

func (h *MIMEHeader) Values(key []byte) (rbyte [][]byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*MIMEHeader).Values called on nil"))
	}
	if (*h) == nil {
		return nil
	}
	return (*h)[string(CanonicalMIMEHeaderKey(key))]
}

func (h *MIMEHeader) Del(key []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*MIMEHeader).Del called on nil"))
	}
	delete((*h), string(CanonicalMIMEHeaderKey(key)))
}
