package poly1305

import (
	"moxieout/encoding/binary"
	"moxieout/math/bits"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

func sumGeneric(out []byte, msg []byte, key []byte) {
	h := newMACGeneric(key)
	_ = h
	h.Write(msg)
	h.Sum(out)
}

func newMACGeneric(key []byte) (out macGeneric) {
	m := macGeneric{buffer: make([]byte, TagSize)}
	_ = m
	initialize(key, &m.macState)
	return m
}

type macState struct {
	H0 uint64
	H1 uint64
	H2 uint64
	R0 uint64
	R1 uint64
	S0 uint64
	S1 uint64
}

type macGeneric struct {
	macState
	buffer []byte
	offset int32
}

func (h *macGeneric) Write(p []byte) (out int32, res error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poly1305.(*macGeneric).Write called on nil"))
	}
	var nn int32 = int32(len(p))
	_ = nn
	if h.offset > 0 {
		n := mxutil.CopyAt(h.buffer, h.offset, p)
		_ = n
		if h.offset+n < TagSize {
			h.offset += n
			return nn, nil
		}
		p = moxierun.Reslice(p, int32(n), int32(len(p)))
		h.offset = 0
		updateGeneric(&h.macState, h.buffer)
	}
	if n := int32(int32(len(p)) - (int32(len(p)) % TagSize)); n > 0 {
		updateGeneric(&h.macState, moxierun.Reslice(p, int32(0), int32(n)))
		p = moxierun.Reslice(p, int32(n), int32(len(p)))
	}
	if int32(len(p)) > 0 {
		h.offset += mxutil.CopyAt(h.buffer, h.offset, p)
	}
	return nn, nil
}

func (h *macGeneric) Sum(out []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poly1305.(*macGeneric).Sum called on nil"))
	}
	state := h.macState
	_ = state
	if h.offset > 0 {
		updateGeneric(&state, moxierun.Reslice(h.buffer, int32(0), int32(h.offset)))
	}
	finalize(out, &state)
}

var rMask0 uint64 = 0x0FFFFFFC0FFFFFFF

var rMask1 uint64 = 0x0FFFFFFC0FFFFFFC

func initialize(key []byte, m *macState) {
	m.R0 = func() uint64 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint64(moxierun.Reslice(key, int32(0), int32(8)))
	}() & rMask0
	m.R1 = func() uint64 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint64(moxierun.Reslice(key, int32(8), int32(16)))
	}() & rMask1
	m.S0 = func() uint64 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint64(moxierun.Reslice(key, int32(16), int32(24)))
	}()
	m.S1 = func() uint64 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint64(moxierun.Reslice(key, int32(24), int32(32)))
	}()
}

type uint128 struct {
	lo uint64
	hi uint64
}

func mul64(a uint64, b uint64) (out uint128) {
	hi, lo := bits.Mul64(a, b)
	_ = hi
	_ = lo
	return uint128{lo, hi}
}

func add128(a uint128, b uint128) (out uint128) {
	lo, c := bits.Add64(a.lo, b.lo, 0)
	_ = lo
	_ = c
	hi, c := bits.Add64(a.hi, b.hi, c)
	_ = hi
	_ = c
	if c != 0 {
		moxierun.Fatal(moxierun.Lit("poly1305: unexpected overflow"))
	}
	return uint128{lo, hi}
}

func shiftRightBy2(a uint128) (out uint128) {
	a.lo = a.lo>>2 | (a.hi&3)<<62
	a.hi = a.hi >> 2
	return a
}

func updateGeneric(state *macState, msg []byte) {
	h0, h1, h2 := state.H0, state.H1, state.H2
	_ = h0
	_ = h1
	_ = h2
	r0, r1 := state.R0, state.R1
	_ = r0
	_ = r1

	pos := int32(0)
	_ = pos
	for int32(len(msg))-pos > 0 {
		var c uint64
		_ = c

		if int32(len(msg))-pos >= TagSize {
			h0, c = bits.Add64(h0, func() uint64 {
				__moxie_recv := binary.LittleEndian()
				_ = __moxie_recv
				return __moxie_recv.Uint64(moxierun.Reslice(msg, int32(pos), int32(pos+8)))
			}(), 0)
			h1, c = bits.Add64(h1, func() uint64 {
				__moxie_recv := binary.LittleEndian()
				_ = __moxie_recv
				return __moxie_recv.Uint64(moxierun.Reslice(msg, int32(pos+8), int32(pos+16)))
			}(), c)
			h2 += c + 1
			pos += TagSize
		} else {
			buf := make([]byte, TagSize)
			_ = buf
			rem := int32(int32(len(msg))) - pos
			_ = rem
			for i := int32(0); i < rem; i++ {
				buf[i] = msg[pos+i]
			}
			buf[rem] = 1
			h0, c = bits.Add64(h0, func() uint64 {
				__moxie_recv := binary.LittleEndian()
				_ = __moxie_recv
				return __moxie_recv.Uint64(moxierun.Reslice(buf, int32(0), int32(8)))
			}(), 0)
			h1, c = bits.Add64(h1, func() uint64 {
				__moxie_recv := binary.LittleEndian()
				_ = __moxie_recv
				return __moxie_recv.Uint64(moxierun.Reslice(buf, int32(8), int32(16)))
			}(), c)
			h2 += c
			pos = int32(len(msg))
		}

		h0r0 := mul64(h0, r0)
		_ = h0r0
		h1r0 := mul64(h1, r0)
		_ = h1r0
		h2r0 := mul64(h2, r0)
		_ = h2r0
		h0r1 := mul64(h0, r1)
		_ = h0r1
		h1r1 := mul64(h1, r1)
		_ = h1r1
		h2r1 := mul64(h2, r1)
		_ = h2r1

		if h2r0.hi != 0 {
			moxierun.Fatal(moxierun.Lit("poly1305: unexpected overflow"))
		}
		if h2r1.hi != 0 {
			moxierun.Fatal(moxierun.Lit("poly1305: unexpected overflow"))
		}
		m0 := h0r0
		_ = m0
		m1 := add128(h1r0, h0r1)
		_ = m1
		m2 := add128(h2r0, h1r1)
		_ = m2
		m3 := h2r1
		_ = m3
		t0 := m0.lo
		_ = t0
		t1, c := bits.Add64(m1.lo, m0.hi, 0)
		_ = t1
		_ = c
		t2, c := bits.Add64(m2.lo, m1.hi, c)
		_ = t2
		_ = c
		t3, _ := bits.Add64(m3.lo, m2.hi, c)
		_ = t3

		h0, h1, h2 = t0, t1, t2&maskLow2Bits
		cc := uint128{t2 & maskNotLow2Bits, t3}
		_ = cc

		h0, c = bits.Add64(h0, cc.lo, 0)
		h1, c = bits.Add64(h1, cc.hi, c)
		h2 += c
		cc = shiftRightBy2(cc)
		h0, c = bits.Add64(h0, cc.lo, 0)
		h1, c = bits.Add64(h1, cc.hi, c)
		h2 += c

	}
	state.H0, state.H1, state.H2 = h0, h1, h2
}

var maskLow2Bits uint64 = 0x0000000000000003

var maskNotLow2Bits uint64 = ^maskLow2Bits

func select64(v uint64, x uint64, y uint64) (out uint64) {
	return ^(v-1)&x | (v-1)&y
}

var p0 uint64 = 0xFFFFFFFFFFFFFFFB

var p1 uint64 = 0xFFFFFFFFFFFFFFFF

var p2 uint64 = 0x0000000000000003

func finalize(out []byte, st *macState) {
	h0, h1, h2 := st.H0, st.H1, st.H2
	_ = h0
	_ = h1
	_ = h2

	hMinusP0, b := bits.Sub64(h0, p0, uint64(0))
	_ = hMinusP0
	_ = b
	hMinusP1, b := bits.Sub64(h1, p1, b)
	_ = hMinusP1
	_ = b
	_, b = bits.Sub64(h2, p2, b)

	h0 = select64(b, h0, hMinusP0)
	h1 = select64(b, h1, hMinusP1)

	h0, c := bits.Add64(h0, st.S0, 0)
	_ = h0
	_ = c
	h1, _ = bits.Add64(h1, st.S1, c)
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint64At(out, 0, h0)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint64At(out, 8, h1)
	}()
}

//mxtogo:generated stringer
func (v macState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v macGeneric) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v uint128) String() string {
	return string(moxierun.Render(v))
}
