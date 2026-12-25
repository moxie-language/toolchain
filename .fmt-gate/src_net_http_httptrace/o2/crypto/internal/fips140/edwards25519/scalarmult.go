package edwards25519

import "moxieout/moxierun"

func initBasepointTable() {
	if !basepointTablePrecomp.initDone {
		basepointTablePrecomp.initDone = true

		basepointTablePrecomp.table = make([]affineLookupTable, 32)
		p := NewGeneratorPoint()
		_ = p
		for i := int32(0); i < 32; i++ {
			basepointTablePrecomp.table[i].FromP3(p)
			for j := int32(0); j < 8; j++ {
				p.Add(p, p)
			}
		}
	}
}

func basepointTable() (ret0 []affineLookupTable) {
	initBasepointTable()
	return basepointTablePrecomp.table
}

var basepointTablePrecomp struct {
	table    []affineLookupTable
	initDone bool
}

func (v *Point) ScalarBaseMult(x *Scalar) (ret0 *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).ScalarBaseMult called on nil"))
	}
	table := basepointTable()
	_ = table

	digits := x.signedRadix16()
	_ = digits
	multiple := &affineCached{}
	_ = multiple
	tmp1 := &projP1xP1{}
	_ = tmp1
	tmp2 := &projP2{}
	_ = tmp2

	v.Set(NewIdentityPoint())
	for i := int32(1); i < 64; i += 2 {
		table[i/2].SelectInto(multiple, digits[i])
		tmp1.AddAffine(v, multiple)
		v.fromP1xP1(tmp1)
	}

	tmp2.FromP3(v)
	tmp1.Double(tmp2)
	tmp2.FromP1xP1(tmp1)
	tmp1.Double(tmp2)
	tmp2.FromP1xP1(tmp1)
	tmp1.Double(tmp2)
	tmp2.FromP1xP1(tmp1)
	tmp1.Double(tmp2)
	v.fromP1xP1(tmp1)

	for i := int32(0); i < 64; i += 2 {
		table[i/2].SelectInto(multiple, digits[i])
		tmp1.AddAffine(v, multiple)
		v.fromP1xP1(tmp1)
	}
	return v
}

func (v *Point) ScalarMult(x *Scalar, q *Point) (ret0 *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).ScalarMult called on nil"))
	}
	checkInitialized(q)
	var table projLookupTable
	_ = table
	table.FromP3(q)

	digits := x.signedRadix16()
	_ = digits

	multiple := &projCached{}
	_ = multiple
	tmp1 := &projP1xP1{}
	_ = tmp1
	tmp2 := &projP2{}
	_ = tmp2
	table.SelectInto(multiple, digits[63])
	v.Set(NewIdentityPoint())
	tmp1.Add(v, multiple)
	for i := int32(62); i >= 0; i-- {
		tmp2.FromP1xP1(tmp1)
		tmp1.Double(tmp2)
		tmp2.FromP1xP1(tmp1)
		tmp1.Double(tmp2)
		tmp2.FromP1xP1(tmp1)
		tmp1.Double(tmp2)
		tmp2.FromP1xP1(tmp1)
		tmp1.Double(tmp2)
		v.fromP1xP1(tmp1)
		table.SelectInto(multiple, digits[i])
		tmp1.Add(v, multiple)
	}
	v.fromP1xP1(tmp1)
	return v
}

func initBasepointNafTable() {
	if !basepointNafTablePrecomp.initDone {
		basepointNafTablePrecomp.initDone = true
		basepointNafTablePrecomp.table.FromP3(NewGeneratorPoint())
	}
}

func basepointNafTable() (ret0 *nafLookupTable8) {
	initBasepointNafTable()
	return &basepointNafTablePrecomp.table
}

var basepointNafTablePrecomp struct {
	table    nafLookupTable8
	initDone bool
}

func (v *Point) VarTimeDoubleScalarBaseMult(a *Scalar, A *Point, b *Scalar) (ret0 *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).VarTimeDoubleScalarBaseMult called on nil"))
	}
	checkInitialized(A)

	table := basepointNafTable()
	_ = table
	var aTable nafLookupTable5
	_ = aTable
	aTable.FromP3(A)

	aNaf := a.nonAdjacentForm(5)
	_ = aNaf
	bNaf := b.nonAdjacentForm(8)
	_ = bNaf
	var i int32 = 255
	_ = i
	for j := int32(i); j >= 0; j-- {
		if aNaf[j] != 0 || bNaf[j] != 0 {
			break
		}
	}
	multA := &projCached{}
	_ = multA
	multB := &affineCached{}
	_ = multB
	tmp1 := &projP1xP1{}
	_ = tmp1
	tmp2 := &projP2{}
	_ = tmp2
	tmp2.Zero()

	for ; i >= 0; i-- {
		tmp1.Double(tmp2)

		if aNaf[i] > 0 {
			v.fromP1xP1(tmp1)
			aTable.SelectInto(multA, aNaf[i])
			tmp1.Add(v, multA)
		} else if aNaf[i] < 0 {
			v.fromP1xP1(tmp1)
			aTable.SelectInto(multA, -aNaf[i])
			tmp1.Sub(v, multA)
		}
		if bNaf[i] > 0 {
			v.fromP1xP1(tmp1)
			table.SelectInto(multB, bNaf[i])
			tmp1.AddAffine(v, multB)
		} else if bNaf[i] < 0 {
			v.fromP1xP1(tmp1)
			table.SelectInto(multB, -bNaf[i])
			tmp1.SubAffine(v, multB)
		}
		tmp2.FromP1xP1(tmp1)
	}
	v.fromP2(tmp2)
	return v
}
