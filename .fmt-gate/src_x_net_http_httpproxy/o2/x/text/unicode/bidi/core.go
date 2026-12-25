package bidi

import (
	"moxieout/fmt"
	"moxieout/log"
	"moxieout/moxierun"
)

type level int8

var implicitLevel level = -1

func (c Class) in(set ...Class) (out bool) {
	for _, s := range set {
		_ = s
		if c == s {
			return true
		}
	}
	return false
}

type paragraph struct {
	initialTypes             []Class
	pairTypes                []bracketType
	pairValues               []rune
	embeddingLevel           level
	resultTypes              []Class
	resultLevels             []level
	matchingPDI              []int32
	matchingIsolateInitiator []int32
}

func newParagraph(types []Class, pairTypes []bracketType, pairValues []rune, levels level) (out *paragraph, res error) {
	var err error
	_ = err
	if err = validateTypes(types); err != nil {
		return nil, err
	}
	if err = validatePbTypes(pairTypes); err != nil {
		return nil, err
	}
	if err = validatePbValues(pairValues, pairTypes); err != nil {
		return nil, err
	}
	if err = validateParagraphEmbeddingLevel(levels); err != nil {
		return nil, err
	}
	p := &paragraph{initialTypes: moxierun.Push([]Class(nil), types...), embeddingLevel: levels, pairTypes: pairTypes, pairValues: pairValues, resultTypes: moxierun.Push([]Class(nil), types...)}
	_ = p
	p.run()
	return p, nil
}

func (p *paragraph) Len() (out int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*paragraph).Len called on nil"))
	}
	return int32(len(p.initialTypes))
}

func (p *paragraph) run() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*paragraph).run called on nil"))
	}
	p.determineMatchingIsolates()

	if p.embeddingLevel == implicitLevel {
		p.embeddingLevel = p.determineParagraphEmbeddingLevel(0, p.Len())
	}

	p.resultLevels = make([]level, p.Len())
	setLevels(p.resultLevels, p.embeddingLevel)

	p.determineExplicitEmbeddingLevels()

	for _, seq := range p.determineIsolatingRunSequences() {
		_ = seq

		seq.resolveWeakTypes()

		resolvePairedBrackets(seq)

		seq.resolveNeutralTypes()

		seq.resolveImplicitLevels()

		seq.applyLevelsAndTypes()
	}

	p.assignLevelsToCharactersRemovedByX9()
}

func (p *paragraph) determineMatchingIsolates() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*paragraph).determineMatchingIsolates called on nil"))
	}
	p.matchingPDI = make([]int32, p.Len())
	p.matchingIsolateInitiator = make([]int32, p.Len())
	for __moxie_i := range p.matchingIsolateInitiator {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		p.matchingIsolateInitiator[i] = -1
	}

	var depthCounter int32
	_ = depthCounter
	for __moxie_i := range p.matchingPDI {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		p.matchingPDI[i] = -1
		if t := p.resultTypes[i]; t.in(LRI, RLI, FSI) {
			depthCounter = 1
			for j := int32(i + 1); j < p.Len(); j++ {
				if u := p.resultTypes[j]; u.in(LRI, RLI, FSI) {
					depthCounter++
				} else if u == PDI {
					if depthCounter--; depthCounter == 0 {
						p.matchingPDI[i] = j
						p.matchingIsolateInitiator[j] = i
						break
					}
				}
			}
			if p.matchingPDI[i] == -1 {
				p.matchingPDI[i] = p.Len()
			}
		}
	}
}

func (p *paragraph) determineParagraphEmbeddingLevel(start int32, end int32) (out level) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*paragraph).determineParagraphEmbeddingLevel called on nil"))
	}
	var strongType Class = unknownClass
	_ = strongType

	for i := start; i < end; i++ {
		if t := p.resultTypes[i]; t.in(L, AL, R) {
			strongType = t
			break
		} else if t.in(FSI, LRI, RLI) {
			i = p.matchingPDI[i]
			if i > end {
				log.Panic(moxierun.AsStringer(moxierun.Lit("assert (i <= end)")))
			}
		}
	}

	switch strongType {
	case unknownClass:

		return 0
	case L:
		return 0
	default:
		return 1
	}
	panic("moxie: unreachable")
}

var maxDepth int32 = 125

type directionalStatusStack struct {
	stackCounter        int32
	embeddingLevelStack []level
	overrideStatusStack []Class
	isolateStatusStack  []bool
}

func (s *directionalStatusStack) empty() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*directionalStatusStack).empty called on nil"))
	}
	s.stackCounter = 0
}

func (s *directionalStatusStack) pop() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*directionalStatusStack).pop called on nil"))
	}
	s.stackCounter--
}

func (s *directionalStatusStack) depth() (out int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*directionalStatusStack).depth called on nil"))
	}
	return s.stackCounter
}

func (s *directionalStatusStack) push(lvl level, overrideStatus Class, isolateStatus bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*directionalStatusStack).push called on nil"))
	}
	s.embeddingLevelStack[s.stackCounter] = lvl
	s.overrideStatusStack[s.stackCounter] = overrideStatus
	s.isolateStatusStack[s.stackCounter] = isolateStatus
	s.stackCounter++
}

func (s *directionalStatusStack) lastEmbeddingLevel() (out level) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*directionalStatusStack).lastEmbeddingLevel called on nil"))
	}
	return s.embeddingLevelStack[s.stackCounter-1]
}

func (s *directionalStatusStack) lastDirectionalOverrideStatus() (out Class) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*directionalStatusStack).lastDirectionalOverrideStatus called on nil"))
	}
	return s.overrideStatusStack[s.stackCounter-1]
}

func (s *directionalStatusStack) lastDirectionalIsolateStatus() (out bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*directionalStatusStack).lastDirectionalIsolateStatus called on nil"))
	}
	return s.isolateStatusStack[s.stackCounter-1]
}

func (p *paragraph) determineExplicitEmbeddingLevels() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*paragraph).determineExplicitEmbeddingLevels called on nil"))
	}
	stack := directionalStatusStack{embeddingLevelStack: make([]level, maxDepth+1), overrideStatusStack: make([]Class, maxDepth+1), isolateStatusStack: make([]bool, maxDepth+1)}
	_ = stack
	var overflowIsolateCount, overflowEmbeddingCount, validIsolateCount int32
	_ = overflowIsolateCount
	_ = overflowEmbeddingCount
	_ = validIsolateCount

	stack.push(p.embeddingLevel, ON, false)

	var isIsolate bool
	_ = isIsolate
	var isRTL bool
	_ = isRTL
	var newLevel level
	_ = newLevel
	for __moxie_i, t := range p.resultTypes {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i

		switch t {
		case RLE, LRE, RLO, LRO, RLI, LRI, FSI:
			isIsolate = t.in(RLI, LRI, FSI)
			isRTL = t.in(RLE, RLO, RLI)

			if t == FSI {
				isRTL = (p.determineParagraphEmbeddingLevel(i+1, p.matchingPDI[i]) == 1)
			}
			if isIsolate {
				p.resultLevels[i] = stack.lastEmbeddingLevel()
				if stack.lastDirectionalOverrideStatus() != ON {
					p.resultTypes[i] = stack.lastDirectionalOverrideStatus()
				}
			}
			if isRTL {

				newLevel = (stack.lastEmbeddingLevel() + 1) | 1
			} else {

				newLevel = (stack.lastEmbeddingLevel() + 2) &^ 1
			}
			if newLevel <= level(maxDepth) && overflowIsolateCount == 0 && overflowEmbeddingCount == 0 {
				if isIsolate {
					validIsolateCount++
				}

				switch t {
				case LRO:
					stack.push(newLevel, L, isIsolate)
				case RLO:
					stack.push(newLevel, R, isIsolate)
				default:
					stack.push(newLevel, ON, isIsolate)
				}

				if !isIsolate {
					p.resultLevels[i] = newLevel
				}
			} else {

				if isIsolate {
					overflowIsolateCount++
				} else {

					if overflowIsolateCount == 0 {
						overflowEmbeddingCount++
					}
				}
			}

		case PDI:
			if overflowIsolateCount > 0 {
				overflowIsolateCount--
			} else if validIsolateCount == 0 {

			} else {
				overflowEmbeddingCount = 0
				for !stack.lastDirectionalIsolateStatus() {
					stack.pop()
				}
				stack.pop()
				validIsolateCount--
			}
			p.resultLevels[i] = stack.lastEmbeddingLevel()

		case PDF:

			p.resultLevels[i] = stack.lastEmbeddingLevel()
			if overflowIsolateCount > 0 {

			} else if overflowEmbeddingCount > 0 {
				overflowEmbeddingCount--
			} else if !stack.lastDirectionalIsolateStatus() && stack.depth() >= 2 {
				stack.pop()
			}
		case B:

			stack.empty()
			overflowIsolateCount = 0
			overflowEmbeddingCount = 0
			validIsolateCount = 0
			p.resultLevels[i] = p.embeddingLevel
		default:
			p.resultLevels[i] = stack.lastEmbeddingLevel()
			if stack.lastDirectionalOverrideStatus() != ON {
				p.resultTypes[i] = stack.lastDirectionalOverrideStatus()
			}
		}
	}
}

type isolatingRunSequence struct {
	p              *paragraph
	indexes        []int32
	types          []Class
	resolvedLevels []level
	level          level
	sos            Class
	eos            Class
}

func (i *isolatingRunSequence) Len() (out int32) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*isolatingRunSequence).Len called on nil"))
	}
	return int32(len(i.indexes))
}

func maxLevel(a level, b level) (out level) {
	if a > b {
		return a
	}
	return b
}

func (p *paragraph) isolatingRunSequence(indexes []int32) (out *isolatingRunSequence) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*paragraph).isolatingRunSequence called on nil"))
	}
	var length int32 = int32(len(indexes))
	_ = length
	types := make([]Class, length)
	_ = types
	for __moxie_i, x := range indexes {
		_ = __moxie_i
		_ = x
		var i int32 = int32(__moxie_i)
		_ = i
		types[i] = p.resultTypes[x]
	}

	prevChar := indexes[0] - 1
	_ = prevChar
	for prevChar >= 0 && isRemovedByX9(p.initialTypes[prevChar]) {
		prevChar--
	}
	prevLevel := p.embeddingLevel
	_ = prevLevel
	if prevChar >= 0 {
		prevLevel = p.resultLevels[prevChar]
	}
	var succLevel level
	_ = succLevel
	lastType := types[length-1]
	_ = lastType
	if lastType.in(LRI, RLI, FSI) {
		succLevel = p.embeddingLevel
	} else {

		limit := indexes[length-1] + 1
		_ = limit
		for ; limit < p.Len() && isRemovedByX9(p.initialTypes[limit]); limit++ {
		}
		succLevel = p.embeddingLevel
		if limit < p.Len() {
			succLevel = p.resultLevels[limit]
		}
	}
	runLevel := p.resultLevels[indexes[0]]
	_ = runLevel
	return &isolatingRunSequence{p: p, indexes: indexes, types: types, level: runLevel, sos: typeForLevel(maxLevel(prevLevel, runLevel)), eos: typeForLevel(maxLevel(succLevel, runLevel))}
}

func (s *isolatingRunSequence) resolveWeakTypes() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*isolatingRunSequence).resolveWeakTypes called on nil"))
	}

	s.assertOnly(L, R, AL, EN, ES, ET, AN, CS, B, S, WS, ON, NSM, LRI, RLI, FSI, PDI)

	precedingCharacterType := s.sos
	_ = precedingCharacterType
	for __moxie_i, t := range s.types {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if t == NSM {
			s.types[i] = precedingCharacterType
		} else {

			precedingCharacterType = t
		}
	}

	for __moxie_i, t := range s.types {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if t == EN {
			for j := int32(i - 1); j >= 0; j-- {
				if tt := s.types[j]; tt.in(L, R, AL) {
					if tt == AL {
						s.types[i] = AN
					}
					break
				}
			}
		}
	}

	for __moxie_i, t := range s.types {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if t == AL {
			s.types[i] = R
		}
	}

	var curType Class
	_ = curType
	var prevSepType Class
	_ = prevSepType
	var succSepType Class
	_ = succSepType
	for i := int32(1); i < s.Len()-1; i++ {
		curType = s.types[i]
		if curType == ES || curType == CS {
			prevSepType = s.types[i-1]
			succSepType = s.types[i+1]
			if prevSepType == EN && succSepType == EN {
				s.types[i] = EN
			} else if s.types[i] == CS && prevSepType == AN && succSepType == AN {
				s.types[i] = AN
			}
		}
	}

	var runStart int32
	_ = runStart
	var runEnd int32
	_ = runEnd
	var checkType Class
	_ = checkType
	for __moxie_i, t := range s.types {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if t == ET {

			runStart = i
			runEnd = s.findRunLimit(runStart, ET)

			checkType = s.sos
			if runStart > 0 {
				checkType = s.types[runStart-1]
			}
			if checkType != EN {
				checkType = s.eos
				if runEnd < int32(len(s.types)) {
					checkType = s.types[runEnd]
				}
			}
			if checkType == EN {
				setTypes(moxierun.Reslice(s.types, int32(runStart), int32(runEnd)), EN)
			}

			i = runEnd
		}
	}

	for __moxie_i, t := range s.types {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if t.in(ES, ET, CS) {
			s.types[i] = ON
		}
	}

	var prevStrongType Class
	_ = prevStrongType
	for __moxie_i, t := range s.types {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if t == EN {

			prevStrongType = s.sos
			for j := int32(i - 1); j >= 0; j-- {
				t = s.types[j]
				if t == L || t == R {

					prevStrongType = t
					break
				}
			}
			if prevStrongType == L {
				s.types[i] = L
			}
		}
	}
}

func (s *isolatingRunSequence) resolveNeutralTypes() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*isolatingRunSequence).resolveNeutralTypes called on nil"))
	}

	s.assertOnly(L, R, EN, AN, B, S, WS, ON, RLI, LRI, FSI, PDI)
	for __moxie_i, t := range s.types {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		switch t {
		case WS, ON, B, S, RLI, LRI, FSI, PDI:
			var runStart int32 = i
			runEnd := s.findRunLimit(runStart, B, S, WS, ON, RLI, LRI, FSI, PDI)

			var leadType, trailType Class

			if runStart == 0 {
				leadType = s.sos
			} else {
				leadType = s.types[runStart-1]
				if leadType.in(AN, EN) {
					leadType = R
				}
			}
			if runEnd == int32(len(s.types)) {
				trailType = s.eos
			} else {
				trailType = s.types[runEnd]
				if trailType.in(AN, EN) {
					trailType = R
				}
			}
			var resolvedType Class
			if leadType == trailType {

				resolvedType = leadType
			} else {

				resolvedType = typeForLevel(s.level)
			}
			setTypes(moxierun.Reslice(s.types, int32(runStart), int32(runEnd)), resolvedType)

			i = runEnd
		}
	}
}

func setLevels(levels []level, newLevel level) {
	for __moxie_i := range levels {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		levels[i] = newLevel
	}
}

func setTypes(types []Class, newType Class) {
	for __moxie_i := range types {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		types[i] = newType
	}
}

func (s *isolatingRunSequence) resolveImplicitLevels() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*isolatingRunSequence).resolveImplicitLevels called on nil"))
	}

	s.assertOnly(L, R, EN, AN)
	s.resolvedLevels = make([]level, int32(len(s.types)))
	setLevels(s.resolvedLevels, s.level)
	if (s.level & 1) == 0 {

		for __moxie_i, t := range s.types {
			_ = __moxie_i
			_ = t
			var i int32 = int32(__moxie_i)
			_ = i

			if t == L {

			} else if t == R {
				s.resolvedLevels[i] += 1
			} else {

				s.resolvedLevels[i] += 2
			}
		}
	} else {

		for __moxie_i, t := range s.types {
			_ = __moxie_i
			_ = t
			var i int32 = int32(__moxie_i)
			_ = i

			if t == R {

			} else {

				s.resolvedLevels[i] += 1
			}
		}
	}
}

func (s *isolatingRunSequence) applyLevelsAndTypes() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*isolatingRunSequence).applyLevelsAndTypes called on nil"))
	}
	for __moxie_i, x := range s.indexes {
		_ = __moxie_i
		_ = x
		var i int32 = int32(__moxie_i)
		_ = i
		s.p.resultTypes[x] = s.types[i]
		s.p.resultLevels[x] = s.resolvedLevels[i]
	}
}

func (s *isolatingRunSequence) findRunLimit(index int32, validSet ...Class) (out int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*isolatingRunSequence).findRunLimit called on nil"))
	}
loop:
	for ; index < int32(len(s.types)); index++ {
		t := s.types[index]
		_ = t
		for _, valid := range validSet {
			_ = valid
			if t == valid {
				continue loop
			}
		}
		return index
	}
	return int32(len(s.types))
}

func (s *isolatingRunSequence) assertOnly(codes ...Class) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*isolatingRunSequence).assertOnly called on nil"))
	}
loop:
	for __moxie_i, t := range s.types {
		var i int32 = int32(__moxie_i)
		_ = i
		for _, c := range codes {
			_ = c
			if t == c {
				continue loop
			}
		}
		log.Panicf(moxierun.Lit("invalid bidi code %v present in assertOnly at position %d"), moxierun.AsStringerUint32(t), moxierun.AsStringerInt32(s.indexes[i]))
	}
}

func (p *paragraph) determineLevelRuns() (out [][]int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*paragraph).determineLevelRuns called on nil"))
	}
	run := []int32{}
	_ = run
	allRuns := [][]int32{}
	_ = allRuns
	currentLevel := implicitLevel
	_ = currentLevel
	for __moxie_i := range p.initialTypes {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if !isRemovedByX9(p.initialTypes[i]) {
			if p.resultLevels[i] != currentLevel {

				if currentLevel >= 0 {

					allRuns = moxierun.Push(allRuns, run)
					run = nil
				}

				currentLevel = p.resultLevels[i]
			}
			run = moxierun.Push(run, i)
		}
	}

	if int32(len(run)) > 0 {
		allRuns = moxierun.Push(allRuns, run)
	}
	return allRuns
}

func (p *paragraph) determineIsolatingRunSequences() (out []*isolatingRunSequence) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*paragraph).determineIsolatingRunSequences called on nil"))
	}
	levelRuns := p.determineLevelRuns()
	_ = levelRuns

	runForCharacter := make([]int32, p.Len())
	_ = runForCharacter
	for __moxie_i, run := range levelRuns {
		_ = __moxie_i
		_ = run
		var i int32 = int32(__moxie_i)
		_ = i
		for _, index := range run {
			_ = index
			runForCharacter[index] = i
		}
	}
	sequences := []*isolatingRunSequence{}
	_ = sequences
	var currentRunSequence []int32
	_ = currentRunSequence
	for _, run := range levelRuns {
		_ = run
		first := run[0]
		_ = first
		if p.initialTypes[first] != PDI || p.matchingIsolateInitiator[first] == -1 {
			currentRunSequence = nil

			for {

				currentRunSequence = moxierun.Push(currentRunSequence, run...)
				last := currentRunSequence[int32(len(currentRunSequence))-1]
				_ = last
				lastT := p.initialTypes[last]
				_ = lastT
				if lastT.in(LRI, RLI, FSI) && p.matchingPDI[last] != p.Len() {
					run = levelRuns[runForCharacter[p.matchingPDI[last]]]
				} else {
					break
				}
			}
			sequences = moxierun.Push(sequences, p.isolatingRunSequence(currentRunSequence))
		}
	}
	return sequences
}

func (p *paragraph) assignLevelsToCharactersRemovedByX9() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*paragraph).assignLevelsToCharactersRemovedByX9 called on nil"))
	}
	for __moxie_i, t := range p.initialTypes {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if t.in(LRE, RLE, LRO, RLO, PDF, BN) {
			p.resultTypes[i] = t
			p.resultLevels[i] = -1
		}
	}

	if p.resultLevels[0] == -1 {
		p.resultLevels[0] = p.embeddingLevel
	}
	for i := int32(1); i < int32(len(p.initialTypes)); i++ {
		if p.resultLevels[i] == -1 {
			p.resultLevels[i] = p.resultLevels[i-1]
		}
	}

}

func (p *paragraph) getLevels(linebreaks []int32) (out []level) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*paragraph).getLevels called on nil"))
	}

	validateLineBreaks(linebreaks, p.Len())
	result := moxierun.Push([]level(nil), p.resultLevels...)
	_ = result

	for __moxie_i, t := range p.initialTypes {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if t.in(B, S) {

			result[i] = p.embeddingLevel

			for j := int32(i - 1); j >= 0; j-- {
				if isWhitespace(p.initialTypes[j]) {

					result[j] = p.embeddingLevel
				} else {
					break
				}
			}
		}
	}
	var start int32 = 0
	_ = start
	for _, limit := range linebreaks {
		_ = limit
		for j := limit - 1; j >= start; j-- {
			if isWhitespace(p.initialTypes[j]) {

				result[j] = p.embeddingLevel
			} else {
				break
			}
		}
		start = limit
	}
	return result
}

func (p *paragraph) getReordering(linebreaks []int32) (out []int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidi.(*paragraph).getReordering called on nil"))
	}
	validateLineBreaks(linebreaks, p.Len())
	return computeMultilineReordering(p.getLevels(linebreaks), linebreaks)
}

func computeMultilineReordering(levels []level, linebreaks []int32) (out []int32) {
	result := make([]int32, int32(len(levels)))
	_ = result
	var start int32 = 0
	_ = start
	for _, limit := range linebreaks {
		_ = limit
		tempLevels := make([]level, limit-start)
		_ = tempLevels
		for k := int32(0); k < limit-start; k++ {
			tempLevels[k] = levels[start+k]
		}
		for __moxie_i, order := range computeReordering(tempLevels) {
			_ = __moxie_i
			_ = order
			var j int32 = int32(__moxie_i)
			_ = j
			result[start+j] = order + start
		}
		start = limit
	}
	return result
}

func computeReordering(levels []level) (out []int32) {
	result := make([]int32, int32(len(levels)))
	_ = result

	for __moxie_i := range result {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		result[i] = i
	}

	highestLevel := level(0)
	_ = highestLevel
	lowestOddLevel := level(maxDepth + 2)
	_ = lowestOddLevel
	for _, lvl := range levels {
		_ = lvl
		if lvl > highestLevel {
			highestLevel = lvl
		}
		if lvl&1 != 0 && lvl < lowestOddLevel {
			lowestOddLevel = lvl
		}
	}
	for lvl := highestLevel; lvl >= lowestOddLevel; lvl-- {
		for i := int32(0); i < int32(len(levels)); i++ {
			if levels[i] >= lvl {
				var start int32 = i
				_ = start
				var limit int32 = i + 1
				_ = limit
				for limit < int32(len(levels)) && levels[limit] >= lvl {
					limit++
				}
				for j, k := int32(start), int32(limit-1); j < k; j, k = j+1, k-1 {
					result[j], result[k] = result[k], result[j]
				}

				i = limit
			}
		}
	}
	return result
}

func isWhitespace(c Class) (out bool) {
	switch c {
	case LRE, RLE, LRO, RLO, PDF, LRI, RLI, FSI, PDI, BN, WS:
		return true
	}
	return false
}

func isRemovedByX9(c Class) (out bool) {
	switch c {
	case LRE, RLE, LRO, RLO, PDF, BN:
		return true
	}
	return false
}

func typeForLevel(lvl level) (out Class) {
	if (lvl & 0x1) == 0 {
		return L
	}
	return R
}

func validateTypes(types []Class) (out error) {
	if int32(len(types)) == 0 {
		return fmt.Errorf(moxierun.Lit("types is null"))
	}
	for __moxie_i, t := range moxierun.Reslice(types, int32(0), int32(int32(len(types))-1)) {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if t == B {
			return fmt.Errorf(moxierun.Lit("B type before end of paragraph at index: %d"), i)
		}
	}
	return nil
}

func validateParagraphEmbeddingLevel(embeddingLevel level) (out error) {
	if embeddingLevel != implicitLevel && embeddingLevel != 0 && embeddingLevel != 1 {
		return fmt.Errorf(moxierun.Lit("illegal paragraph embedding level: %d"), embeddingLevel)
	}
	return nil
}

func validateLineBreaks(linebreaks []int32, textLength int32) (out error) {
	var prev int32 = 0
	_ = prev
	for __moxie_i, next := range linebreaks {
		_ = __moxie_i
		_ = next
		var i int32 = int32(__moxie_i)
		_ = i
		if next <= prev {
			return fmt.Errorf(moxierun.Lit("bad linebreak: %d at index: %d"), next, i)
		}
		prev = next
	}
	if prev != textLength {
		return fmt.Errorf(moxierun.Lit("last linebreak was %d, want %d"), prev, textLength)
	}
	return nil
}

func validatePbTypes(pairTypes []bracketType) (out error) {
	if int32(len(pairTypes)) == 0 {
		return fmt.Errorf(moxierun.Lit("pairTypes is null"))
	}
	for __moxie_i, pt := range pairTypes {
		_ = __moxie_i
		_ = pt
		var i int32 = int32(__moxie_i)
		_ = i
		switch pt {
		case bpNone, bpOpen, bpClose:
		default:
			return fmt.Errorf(moxierun.Lit("illegal pairType value at %d: %v"), i, pairTypes[i])
		}
	}
	return nil
}

func validatePbValues(pairValues []rune, pairTypes []bracketType) (out error) {
	if pairValues == nil {
		return fmt.Errorf(moxierun.Lit("pairValues is null"))
	}
	if int32(len(pairTypes)) != int32(len(pairValues)) {
		return fmt.Errorf(moxierun.Lit("pairTypes is different length from pairValues"))
	}
	return nil
}

//mxtogo:generated stringer
func (v paragraph) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v directionalStatusStack) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v isolatingRunSequence) String() string {
	return string(moxierun.Render(v))
}
