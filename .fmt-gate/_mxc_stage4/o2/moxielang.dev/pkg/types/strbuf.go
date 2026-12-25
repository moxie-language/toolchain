package types

import "moxieout/moxierun"

type strbuf struct {
	b []byte
}

func (s *strbuf) WriteString(x []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*strbuf).WriteString called on nil"))
	}
	for i := int32(0); i < int32(len(x)); i++ {
		growU8s(&s.b, x[i])
	}
}

func (s *strbuf) WriteByte(c byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*strbuf).WriteByte called on nil"))
	}
	growU8s(&s.b, c)
}

func (s strbuf) String() (out string) { return string(s.b) }
