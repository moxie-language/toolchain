package netip

import (
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type uint128 struct {
	hi uint64
	lo uint64
}

func mask6(n int32) (ruint128 uint128) {
	return uint128{^(^uint64(0) >> n), ^uint64(0) << (128 - n)}
}

func (u *uint128) isZero() (rok bool) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*uint128).isZero called on nil"))
	}
	return u.hi|u.lo == 0
}

func (u *uint128) and(m uint128) (ruint128 uint128) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*uint128).and called on nil"))
	}
	return uint128{u.hi & m.hi, u.lo & m.lo}
}

func (u *uint128) xor(m uint128) (ruint128 uint128) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*uint128).xor called on nil"))
	}
	return uint128{u.hi ^ m.hi, u.lo ^ m.lo}
}

func (u *uint128) or(m uint128) (ruint128 uint128) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*uint128).or called on nil"))
	}
	return uint128{u.hi | m.hi, u.lo | m.lo}
}

func (u *uint128) not() (ruint128 uint128) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*uint128).not called on nil"))
	}
	return uint128{^u.hi, ^u.lo}
}

func (u *uint128) subOne() (ruint128 uint128) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*uint128).subOne called on nil"))
	}
	lo, borrow := bits.Sub64(u.lo, 1, 0)
	_ = lo
	_ = borrow
	return uint128{u.hi - borrow, lo}
}

func (u *uint128) addOne() (ruint128 uint128) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*uint128).addOne called on nil"))
	}
	lo, carry := bits.Add64(u.lo, 1, 0)
	_ = lo
	_ = carry
	return uint128{u.hi + carry, lo}
}

func (u *uint128) halves() (ruint64 []*uint64) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*uint128).halves called on nil"))
	}
	return []*uint64{&u.hi, &u.lo}
}

func (u *uint128) bitsSetFrom(bit uint8) (ruint128 uint128) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*uint128).bitsSetFrom called on nil"))
	}
	return u.or(func() uint128 {
		__moxie_recv := mask6(int32(bit))
		_ = __moxie_recv
		return __moxie_recv.not()
	}())
}

func (u *uint128) bitsClearedFrom(bit uint8) (ruint128 uint128) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*uint128).bitsClearedFrom called on nil"))
	}
	return u.and(mask6(int32(bit)))
}

//mxtogo:generated stringer
func (v uint128) String() string {
	return string(moxierun.Render(v))
}
