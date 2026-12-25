package bidi

import (
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

type Properties struct {
	entry uint8
	last  uint8
}

func _trie() (out *bidiTrie) { return newBidiTrie(0) }

func (p *Properties) Class() (out Class) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Properties).Class called on nil"))
	}
	c := Class(p.entry & 0x0F)
	_ = c
	if c == Control {
		c = _controlByteToClass()[p.last&0xF]
	}
	return c
}

func (p *Properties) IsBracket() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Properties).IsBracket called on nil"))
	}
	return p.entry&0xF0 != 0
}

func (p *Properties) IsOpeningBracket() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Properties).IsOpeningBracket called on nil"))
	}
	return p.entry&uint8(openMask) != 0
}

func (p *Properties) reverseBracket(r rune) (out rune) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*Properties).reverseBracket called on nil"))
	}
	return _xorMasks()[p.entry>>xorMaskShift] ^ r
}

func _controlByteToClass() (out []Class) {
	return []Class{0xD: LRO, 0xE: RLO, 0xA: LRE, 0xB: RLE, 0xC: PDF, 0x6: LRI, 0x7: RLI, 0x8: FSI, 0x9: PDI, 15: 0}

}

func LookupRune(r rune) (p Properties, size int32) {

	buf := make([]byte, 4)
	_ = buf
	n := utf8.EncodeRuneAt(buf, 0, r)
	_ = n
	return Lookup(moxierun.Reslice(buf, int32(0), int32(n)))
}

func Lookup(s []byte) (p Properties, sz int32) {
	c0 := s[0]
	_ = c0
	switch {
	case c0 < 0x80:
		return Properties{entry: _bidiValues()[c0]}, 1
	case c0 < 0xC2:
		return Properties{}, 1
	case c0 < 0xE0:
		if int32(len(s)) < 2 {
			return Properties{}, 0
		}
		i := _bidiIndex()[c0]
		c1 := s[1]
		if c1 < 0x80 || 0xC0 <= c1 {
			return Properties{}, 1
		}
		return Properties{entry: func() uint8 {
			__moxie_recv := _trie()
			_ = __moxie_recv
			return __moxie_recv.lookupValue(uint32(i), c1)
		}()}, 2
	case c0 < 0xF0:
		if int32(len(s)) < 3 {
			return Properties{}, 0
		}
		i := _bidiIndex()[c0]
		c1 := s[1]
		if c1 < 0x80 || 0xC0 <= c1 {
			return Properties{}, 1
		}
		o := uint32(i)<<6 + uint32(c1)
		i = _bidiIndex()[o]
		c2 := s[2]
		if c2 < 0x80 || 0xC0 <= c2 {
			return Properties{}, 1
		}
		return Properties{entry: func() uint8 {
			__moxie_recv := _trie()
			_ = __moxie_recv
			return __moxie_recv.lookupValue(uint32(i), c2)
		}(), last: c2}, 3
	case c0 < 0xF8:
		if int32(len(s)) < 4 {
			return Properties{}, 0
		}
		i := _bidiIndex()[c0]
		c1 := s[1]
		if c1 < 0x80 || 0xC0 <= c1 {
			return Properties{}, 1
		}
		o := uint32(i)<<6 + uint32(c1)
		i = _bidiIndex()[o]
		c2 := s[2]
		if c2 < 0x80 || 0xC0 <= c2 {
			return Properties{}, 1
		}
		o = uint32(i)<<6 + uint32(c2)
		i = _bidiIndex()[o]
		c3 := s[3]
		if c3 < 0x80 || 0xC0 <= c3 {
			return Properties{}, 1
		}
		return Properties{entry: func() uint8 {
			__moxie_recv := _trie()
			_ = __moxie_recv
			return __moxie_recv.lookupValue(uint32(i), c3)
		}()}, 4
	}

	return Properties{}, 1
}

func LookupString(s []byte) (p Properties, sz int32) {
	c0 := s[0]
	_ = c0
	switch {
	case c0 < 0x80:
		return Properties{entry: _bidiValues()[c0]}, 1
	case c0 < 0xC2:
		return Properties{}, 1
	case c0 < 0xE0:
		if int32(len(s)) < 2 {
			return Properties{}, 0
		}
		i := _bidiIndex()[c0]
		c1 := s[1]
		if c1 < 0x80 || 0xC0 <= c1 {
			return Properties{}, 1
		}
		return Properties{entry: func() uint8 {
			__moxie_recv := _trie()
			_ = __moxie_recv
			return __moxie_recv.lookupValue(uint32(i), c1)
		}()}, 2
	case c0 < 0xF0:
		if int32(len(s)) < 3 {
			return Properties{}, 0
		}
		i := _bidiIndex()[c0]
		c1 := s[1]
		if c1 < 0x80 || 0xC0 <= c1 {
			return Properties{}, 1
		}
		o := uint32(i)<<6 + uint32(c1)
		i = _bidiIndex()[o]
		c2 := s[2]
		if c2 < 0x80 || 0xC0 <= c2 {
			return Properties{}, 1
		}
		return Properties{entry: func() uint8 {
			__moxie_recv := _trie()
			_ = __moxie_recv
			return __moxie_recv.lookupValue(uint32(i), c2)
		}(), last: c2}, 3
	case c0 < 0xF8:
		if int32(len(s)) < 4 {
			return Properties{}, 0
		}
		i := _bidiIndex()[c0]
		c1 := s[1]
		if c1 < 0x80 || 0xC0 <= c1 {
			return Properties{}, 1
		}
		o := uint32(i)<<6 + uint32(c1)
		i = _bidiIndex()[o]
		c2 := s[2]
		if c2 < 0x80 || 0xC0 <= c2 {
			return Properties{}, 1
		}
		o = uint32(i)<<6 + uint32(c2)
		i = _bidiIndex()[o]
		c3 := s[3]
		if c3 < 0x80 || 0xC0 <= c3 {
			return Properties{}, 1
		}
		return Properties{entry: func() uint8 {
			__moxie_recv := _trie()
			_ = __moxie_recv
			return __moxie_recv.lookupValue(uint32(i), c3)
		}()}, 4
	}

	return Properties{}, 1
}

//mxtogo:generated stringer
func (v Properties) String() string {
	return string(moxierun.Render(v))
}
