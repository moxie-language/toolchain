package bidi

import (
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/sort"
)

type bracketType byte

const (
	bpNone  bracketType = 0
	bpOpen              = bracketType(1)
	bpClose             = bracketType(2)
)

type bracketPair struct {
	opener int32
	closer int32
}

func (b bracketPair) String() (out string) {
	return string(fmt.Sprintf(moxierun.Lit("(%v, %v)"), b.opener, b.closer))
}

type bracketPairs []bracketPair

func (b *bracketPairs) Len() (out int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*bracketPairs).Len called on nil"))
	}
	return int32(len(*b))
}

func (b *bracketPairs) Swap(i int32, j int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*bracketPairs).Swap called on nil"))
	}
	t := (*b)[i]
	_ = t
	(*b)[i] = (*b)[j]
	(*b)[j] = t
}

func (b *bracketPairs) Less(i int32, j int32) (out bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*bracketPairs).Less called on nil"))
	}
	return (*b)[i].opener < (*b)[j].opener
}

func resolvePairedBrackets(s *isolatingRunSequence) {
	p := bracketPairer{sos: s.sos, openers: nil, codesIsolatedRun: s.types, indexes: s.indexes}
	_ = p
	dirEmbed := L
	_ = dirEmbed
	if s.level&1 != 0 {
		dirEmbed = R
	}
	p.locateBrackets(s.p.pairTypes, s.p.pairValues)
	p.resolveBrackets(dirEmbed, s.p.initialTypes)
}

type bracketPairer struct {
	sos              Class
	openers          []int32
	pairPositions    bracketPairs
	codesIsolatedRun []Class
	indexes          []int32
}

func (p *bracketPairer) matchOpener(pairValues []rune, opener int32, closer int32) (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*bracketPairer).matchOpener called on nil"))
	}
	return pairValues[p.indexes[opener]] == pairValues[p.indexes[closer]]
}

var maxPairingDepth int32 = 63

func (p *bracketPairer) locateBrackets(pairTypes []bracketType, pairValues []rune) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*bracketPairer).locateBrackets called on nil"))
	}

	var count int32
	_ = count
	var opener int32
	_ = opener
	for __moxie_i, index := range p.indexes {
		_ = __moxie_i
		_ = index
		var i int32 = int32(__moxie_i)
		_ = i

		if pairTypes[index] == bpNone || p.codesIsolatedRun[i] != ON {

			continue
		}
		switch pairTypes[index] {
		case bpOpen:

			if int32(len(p.openers)) == maxPairingDepth {
				p.openers = nil
				return
			}

			p.openers = moxierun.Push(p.openers, i)
		case bpClose:

			count = 0
			for j := int32(int32(len(p.openers)) - 1); j >= 0; j-- {
				count++
				opener = p.openers[j]
				if p.matchOpener(pairValues, opener, i) {

					p.pairPositions = moxierun.Push(p.pairPositions, bracketPair{opener, i})

					p.openers = moxierun.Resize(p.openers, int32(len(p.openers))-count)
					break
				}
			}
			sort.Sort(&p.pairPositions)
		}

	}
}

func (p *bracketPairer) getStrongTypeN0(index int32) (out Class) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*bracketPairer).getStrongTypeN0 called on nil"))
	}
	switch p.codesIsolatedRun[index] {

	case EN, AN, AL, R:
		return R
	case L:
		return L
	default:
		return ON
	}
	panic("moxie: unreachable")
}

func (p *bracketPairer) classifyPairContent(loc bracketPair, dirEmbed Class) (out Class) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*bracketPairer).classifyPairContent called on nil"))
	}
	dirOpposite := ON
	_ = dirOpposite
	for i := loc.opener + 1; i < loc.closer; i++ {
		dir := p.getStrongTypeN0(i)
		_ = dir
		if dir == ON {
			continue
		}
		if dir == dirEmbed {
			return dir
		}
		dirOpposite = dir
	}

	return dirOpposite
}

func (p *bracketPairer) classBeforePair(loc bracketPair) (out Class) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*bracketPairer).classBeforePair called on nil"))
	}
	for i := loc.opener - 1; i >= 0; i-- {
		if dir := p.getStrongTypeN0(i); dir != ON {
			return dir
		}
	}

	return p.sos
}

func (p *bracketPairer) assignBracketType(loc bracketPair, dirEmbed Class, initialTypes []Class) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*bracketPairer).assignBracketType called on nil"))
	}

	dirPair := p.classifyPairContent(loc, dirEmbed)
	_ = dirPair

	if dirPair == ON {
		return
	}
	if dirPair != dirEmbed {

		dirPair = p.classBeforePair(loc)
		if dirPair == dirEmbed || dirPair == ON {

			dirPair = dirEmbed
		}
	}

	p.setBracketsToType(loc, dirPair, initialTypes)
}

func (p *bracketPairer) setBracketsToType(loc bracketPair, dirPair Class, initialTypes []Class) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*bracketPairer).setBracketsToType called on nil"))
	}
	p.codesIsolatedRun[loc.opener] = dirPair
	p.codesIsolatedRun[loc.closer] = dirPair

	var index int32
	_ = index
	for i := loc.opener + 1; i < loc.closer; i++ {
		index = p.indexes[i]
		if initialTypes[index] != NSM {
			break
		}
		p.codesIsolatedRun[i] = dirPair
	}
	for i := loc.closer + 1; i < int32(len(p.indexes)); i++ {
		index = p.indexes[i]
		if initialTypes[index] != NSM {
			break
		}
		p.codesIsolatedRun[i] = dirPair
	}
}

func (p *bracketPairer) resolveBrackets(dirEmbed Class, initialTypes []Class) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*bracketPairer).resolveBrackets called on nil"))
	}
	for _, loc := range p.pairPositions {
		_ = loc
		p.assignBracketType(loc, dirEmbed, initialTypes)
	}
}

//mxtogo:generated stringer
func (v bracketPairer) String() string {
	return string(moxierun.Render(v))
}
