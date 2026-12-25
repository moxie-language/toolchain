package norm

import (
	"moxieout/encoding/binary"
	"moxieout/moxierun"
)

var qcInfoMask int32 = 0x3F

var headerLenMask int32 = 0x3F

var headerFlagsMask int32 = 0xC0

type Properties struct {
	pos   uint8
	size  uint8
	ccc   uint8
	tccc  uint8
	nLead uint8
	flags qcInfo
	index uint16
}

type lookupFunc func(b input, i int32) Properties

type formInfo struct {
	form          Form
	composing     bool
	compatibility bool
	info          lookupFunc
	nextMain      iterFunc
}

var formTable []*formInfo

func initFormTable() (out []*formInfo) {
	if formTable != nil {
		return formTable
	}
	formTable = []*formInfo{{form: NFC, composing: true, compatibility: false, info: lookupInfoNFC, nextMain: nextComposed}, {form: NFD, composing: false, compatibility: false, info: lookupInfoNFC, nextMain: nextDecomposed}, {form: NFKC, composing: true, compatibility: true, info: lookupInfoNFKC, nextMain: nextComposed}, {form: NFKD, composing: false, compatibility: true, info: lookupInfoNFKC, nextMain: nextDecomposed}}
	return formTable
}

func (p *Properties) BoundaryBefore() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).BoundaryBefore called on nil"))
	}
	if p.ccc == 0 && !p.combinesBackward() {
		return true
	}

	return false
}

func (p *Properties) BoundaryAfter() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).BoundaryAfter called on nil"))
	}

	return p.isInert()
}

type qcInfo uint8

func (p *Properties) isYesC() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).isYesC called on nil"))
	}
	return p.flags&0x10 == 0
}

func (p *Properties) isYesD() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).isYesD called on nil"))
	}
	return p.flags&0x4 == 0
}

func (p *Properties) combinesForward() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).combinesForward called on nil"))
	}
	return p.flags&0x20 != 0
}

func (p *Properties) combinesBackward() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).combinesBackward called on nil"))
	}
	return p.flags&0x8 != 0
}

func (p *Properties) hasDecomposition() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).hasDecomposition called on nil"))
	}
	return p.flags&0x4 != 0
}

func (p *Properties) isInert() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).isInert called on nil"))
	}
	return p.flags&qcInfo(qcInfoMask) == 0 && p.ccc == 0
}

func (p *Properties) multiSegment() (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).multiSegment called on nil"))
	}
	return p.index >= firstMulti && p.index < endMulti
}

func (p *Properties) nLeadingNonStarters() (out uint8) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).nLeadingNonStarters called on nil"))
	}
	return p.nLead
}

func (p *Properties) nTrailingNonStarters() (out uint8) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).nTrailingNonStarters called on nil"))
	}
	return uint8(p.flags & 0x03)
}

func (p *Properties) Decomposition() (out []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).Decomposition called on nil"))
	}

	if p.index == 0 {
		return nil
	}
	d := _decomps()
	_ = d
	i := p.index
	_ = i
	n := d[i] & byte(headerLenMask)
	_ = n
	i++
	return []byte(moxierun.Reslice(d, int32(i), int32(i+uint16(n))))
}

func (p *Properties) Size() (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).Size called on nil"))
	}
	return int32(p.size)
}

func (p *Properties) CCC() (out uint8) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).CCC called on nil"))
	}
	if p.index >= firstCCCZeroExcept {
		return 0
	}
	return _ccc()[p.ccc]
}

func (p *Properties) LeadCCC() (out uint8) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).LeadCCC called on nil"))
	}
	return _ccc()[p.ccc]
}

func (p *Properties) TrailCCC() (out uint8) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Properties).TrailCCC called on nil"))
	}
	return _ccc()[p.tccc]
}

func initRecompMap() {
	recompMap = map[uint32]rune{}
	buf := make([]byte, 8)
	_ = buf
	for i := int32(0); i < int32(len(recompMapPacked)); i += 8 {
		copy(buf, moxierun.Reslice(recompMapPacked, int32(i), int32(i+8)))
		key := func() uint32 {
			__moxie_recv := binary.BigEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32(moxierun.Reslice(buf, int32(0), int32(4)))
		}()
		_ = key
		val := func() uint32 {
			__moxie_recv := binary.BigEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32(moxierun.Reslice(buf, int32(4), int32(len(buf))))
		}()
		_ = val
		recompMap[key] = rune(val)
	}
}

func combine(a rune, b rune) (out rune) {
	key := uint32(uint16(a))<<16 + uint32(uint16(b))
	_ = key
	if recompMap == nil {
		moxierun.Fatal(moxierun.Lit("caller error"))
	}
	return recompMap[key]
}

func lookupInfoNFC(b input, i int32) (out Properties) {
	v, sz := b.charinfoNFC(i)
	_ = v
	_ = sz
	return compInfo(v, sz)
}

func lookupInfoNFKC(b input, i int32) (out Properties) {
	v, sz := b.charinfoNFKC(i)
	_ = v
	_ = sz
	return compInfo(v, sz)
}

func (f Form) Properties(s []byte) (out Properties) {
	if f == NFC || f == NFD {
		return compInfo(func() (uint16, int32) {
			__moxie_recv := _nfcData()
			_ = __moxie_recv
			return __moxie_recv.lookup(s)
		}())
	}
	return compInfo(func() (uint16, int32) {
		__moxie_recv := _nfkcData()
		_ = __moxie_recv
		return __moxie_recv.lookup(s)
	}())
}

func (f Form) PropertiesString(s []byte) (out Properties) {
	if f == NFC || f == NFD {
		return compInfo(func() (uint16, int32) {
			__moxie_recv := _nfcData()
			_ = __moxie_recv
			return __moxie_recv.lookupString(s)
		}())
	}
	return compInfo(func() (uint16, int32) {
		__moxie_recv := _nfkcData()
		_ = __moxie_recv
		return __moxie_recv.lookupString(s)
	}())
}

func compInfo(v uint16, sz int32) (out Properties) {
	if v == 0 {
		return Properties{size: uint8(sz)}
	} else if v >= 0x8000 {
		pv := Properties{size: uint8(sz), ccc: uint8(v), tccc: uint8(v), flags: qcInfo(v >> 8)}
		_ = pv
		if pv.ccc > 0 || pv.combinesBackward() {
			pv.nLead = uint8(pv.flags & 0x3)
		}
		return pv
	}

	d := _decomps()
	_ = d
	h := d[v]
	_ = h
	f := (qcInfo(h&byte(headerFlagsMask)) >> 2) | 0x4
	_ = f
	p := Properties{size: uint8(sz), flags: f, index: v}
	_ = p
	if v >= firstCCC {
		v += uint16(h&byte(headerLenMask)) + 1
		c := d[v]
		_ = c
		p.tccc = c >> 2
		p.flags |= qcInfo(c & 0x3)
		if v >= firstLeadingCCC {
			p.nLead = c & 0x3
			if v >= firstStarterWithNLead {

				p.flags &= 0x03
				p.index = 0
				return p
			}
			p.ccc = d[v+1]
		}
	}
	return p
}

//mxtogo:generated stringer
func (v Properties) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v lookupFunc) String() string {
	return string("func(b input, i int32) Properties")
}

//mxtogo:generated stringer
func (v formInfo) String() string {
	return string(moxierun.Render(v))
}
