package edwards25519

import (
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/moxierun"
)

type projLookupTable struct {
	points []projCached
}

type affineLookupTable struct {
	points []affineCached
}

type nafLookupTable5 struct {
	points []projCached
}

type nafLookupTable8 struct {
	points []affineCached
}

func (v *projLookupTable) FromP3(q *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projLookupTable).FromP3 called on nil"))
	}
	v.points = make([]projCached, 8)

	v.points[0].FromP3(q)
	tmpP3 := Point{}
	_ = tmpP3
	tmpP1xP1 := projP1xP1{}
	_ = tmpP1xP1
	for i := int32(0); i < 7; i++ {

		v.points[i+1].FromP3(tmpP3.fromP1xP1(tmpP1xP1.Add(q, &v.points[i])))
	}
}

func (v *affineLookupTable) FromP3(q *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*affineLookupTable).FromP3 called on nil"))
	}
	v.points = make([]affineCached, 8)

	v.points[0].FromP3(q)
	tmpP3 := Point{}
	_ = tmpP3
	tmpP1xP1 := projP1xP1{}
	_ = tmpP1xP1
	for i := int32(0); i < 7; i++ {

		v.points[i+1].FromP3(tmpP3.fromP1xP1(tmpP1xP1.AddAffine(q, &v.points[i])))
	}
}

func (v *nafLookupTable5) FromP3(q *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*nafLookupTable5).FromP3 called on nil"))
	}
	v.points = make([]projCached, 8)

	v.points[0].FromP3(q)
	q2 := Point{}
	_ = q2
	q2.Add(q, q)
	tmpP3 := Point{}
	_ = tmpP3
	tmpP1xP1 := projP1xP1{}
	_ = tmpP1xP1
	for i := int32(0); i < 7; i++ {
		v.points[i+1].FromP3(tmpP3.fromP1xP1(tmpP1xP1.Add(&q2, &v.points[i])))
	}
}

func (v *nafLookupTable8) FromP3(q *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*nafLookupTable8).FromP3 called on nil"))
	}
	v.points = make([]affineCached, 64)
	v.points[0].FromP3(q)
	q2 := Point{}
	_ = q2
	q2.Add(q, q)
	tmpP3 := Point{}
	_ = tmpP3
	tmpP1xP1 := projP1xP1{}
	_ = tmpP1xP1
	for i := int32(0); i < 63; i++ {
		v.points[i+1].FromP3(tmpP3.fromP1xP1(tmpP1xP1.AddAffine(&q2, &v.points[i])))
	}
}

func (v *projLookupTable) SelectInto(dest *projCached, x int8) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projLookupTable).SelectInto called on nil"))
	}

	xmask := x >> 7
	_ = xmask
	xabs := uint8((x + xmask) ^ xmask)
	_ = xabs
	dest.Zero()
	for j := int32(1); j <= 8; j++ {

		cond := subtle.ConstantTimeByteEq(xabs, uint8(j))
		_ = cond
		dest.Select(&v.points[j-1], dest, cond)
	}

	dest.CondNeg(int32(xmask & 1))
}

func (v *affineLookupTable) SelectInto(dest *affineCached, x int8) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*affineLookupTable).SelectInto called on nil"))
	}

	xmask := x >> 7
	_ = xmask
	xabs := uint8((x + xmask) ^ xmask)
	_ = xabs
	dest.Zero()
	for j := int32(1); j <= 8; j++ {

		cond := subtle.ConstantTimeByteEq(xabs, uint8(j))
		_ = cond
		dest.Select(&v.points[j-1], dest, cond)
	}

	dest.CondNeg(int32(xmask & 1))
}

func (v *nafLookupTable5) SelectInto(dest *projCached, x int8) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*nafLookupTable5).SelectInto called on nil"))
	}
	*dest = v.points[x/2]
}

func (v *nafLookupTable8) SelectInto(dest *affineCached, x int8) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*nafLookupTable8).SelectInto called on nil"))
	}
	*dest = v.points[x/2]
}

//mxtogo:generated stringer
func (v projLookupTable) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v affineLookupTable) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nafLookupTable5) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nafLookupTable8) String() string {
	return string(moxierun.Render(v))
}
