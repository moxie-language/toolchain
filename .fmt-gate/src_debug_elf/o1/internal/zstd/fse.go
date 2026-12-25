package zstd

import (
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type fseEntry struct {
	sym  uint8
	bits uint8
	base uint16
}

func (r *Reader) readFSE(data []byte, off int32, maxSym int32, maxBits int32, table []fseEntry) (tableBits int32, roff int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).readFSE called on nil"))
	}
	br := r.makeBitReader(data, off)
	_ = br
	if berr := br.moreBits(); berr != nil {
		return 0, 0, berr
	}
	accuracyLog := int32(br.val(4)) + 5
	_ = accuracyLog
	if accuracyLog > maxBits {
		return 0, 0, br.makeError(moxierun.Lit("FSE accuracy log too large"))
	}
	var remaining int32 = (1 << accuracyLog) + 1
	_ = remaining
	var threshold int32 = 1 << accuracyLog
	_ = threshold

	bitsNeeded := accuracyLog + 1
	_ = bitsNeeded
	var sym int32 = 0
	_ = sym

	prev0 := false
	_ = prev0
	norm := make([]int16, 256)
	_ = norm
	for remaining > 1 && sym <= maxSym {
		if berr := br.moreBits(); berr != nil {
			return 0, 0, berr
		}
		if prev0 {
			var zsym int32 = sym
			_ = zsym
			for (br.bits & 0xfff) == 0xfff {
				zsym += 3 * 6
				br.bits >>= 12
				br.cnt -= 12
				if berr := br.moreBits(); berr != nil {
					return 0, 0, berr
				}
			}
			for (br.bits & 3) == 3 {
				zsym += 3
				br.bits >>= 2
				br.cnt -= 2
				if berr := br.moreBits(); berr != nil {
					return 0, 0, berr
				}
			}

			zsym += int32(br.val(2))
			if zsym > maxSym {
				return 0, 0, br.makeError(moxierun.Lit("FSE symbol index overflow"))
			}
			for ; sym < zsym; sym++ {
				norm[uint8(sym)] = 0
			}
			prev0 = false
			continue
		}
		var limit int32 = (2*threshold - 1) - remaining
		_ = limit
		var count int32
		_ = count
		if int32(br.bits&uint32(threshold-1)) < limit {

			count = int32(br.bits & uint32((threshold - 1)))
			br.bits >>= bitsNeeded - 1
			br.cnt -= uint32(bitsNeeded - 1)
		} else {

			count = int32(br.bits & uint32((2*threshold - 1)))
			if count >= threshold {
				count -= limit
			}
			br.bits >>= bitsNeeded
			br.cnt -= uint32(bitsNeeded)
		}
		count--
		if count >= 0 {
			remaining -= count
		} else {
			remaining--
		}
		if sym >= 256 {
			return 0, 0, br.makeError(moxierun.Lit("FSE sym overflow"))
		}
		norm[uint8(sym)] = int16(count)
		sym++
		prev0 = count == 0
		for remaining < threshold {
			bitsNeeded--
			threshold >>= 1
		}
	}
	if remaining != 1 {
		return 0, 0, br.makeError(moxierun.Lit("too many symbols in FSE table"))
	}
	for ; sym <= maxSym; sym++ {
		norm[uint8(sym)] = 0
	}
	br.backup()
	if berr := r.buildFSE(off, moxierun.Reslice(norm, int32(0), int32(maxSym+1)), table, accuracyLog); berr != nil {
		return 0, 0, berr
	}
	return accuracyLog, int32(br.off), nil
}

func (r *Reader) buildFSE(off int32, norm []int16, table []fseEntry, tableBits int32) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).buildFSE called on nil"))
	}
	var tableSize int32 = 1 << tableBits
	_ = tableSize
	var highThreshold int32 = tableSize - 1
	_ = highThreshold
	next := make([]uint16, 256)
	_ = next
	for __moxie_i, n := range norm {
		_ = __moxie_i
		_ = n
		var i int32 = int32(__moxie_i)
		_ = i
		if n >= 0 {
			next[uint8(i)] = uint16(n)
		} else {
			table[highThreshold].sym = uint8(i)
			highThreshold--
			next[uint8(i)] = 1
		}
	}
	var pos int32 = 0
	_ = pos
	var step int32 = (tableSize >> 1) + (tableSize >> 3) + 3
	_ = step
	var mask int32 = tableSize - 1
	_ = mask
	for __moxie_i, n := range norm {
		_ = __moxie_i
		_ = n
		var i int32 = int32(__moxie_i)
		_ = i
		for j := int32(0); j < int32(n); j++ {
			table[pos].sym = uint8(i)
			pos = (pos + step) & mask
			for pos > highThreshold {
				pos = (pos + step) & mask
			}
		}
	}
	if pos != 0 {
		return r.makeError(off, moxierun.Lit("FSE count error"))
	}
	for i := int32(0); i < tableSize; i++ {
		sym := table[i].sym
		_ = sym
		nextState := next[sym]
		_ = nextState
		next[sym]++
		if nextState == 0 {
			return r.makeError(off, moxierun.Lit("FSE state error"))
		}
		highBit := 15 - bits.LeadingZeros16(nextState)
		_ = highBit
		nbits := tableBits - highBit
		_ = nbits
		table[i].bits = uint8(nbits)
		table[i].base = (nextState << nbits) - uint16(tableSize)
	}
	return nil
}

type fseBaselineEntry struct {
	baseline uint32
	basebits uint8
	bits     uint8
	base     uint16
}

var literalLengthOffset uint8 = 16

func (r *Reader) makeLiteralBaselineFSE(off int32, fseTable []fseEntry, baselineTable []fseBaselineEntry) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).makeLiteralBaselineFSE called on nil"))
	}
	for __moxie_i, e := range fseTable {
		_ = __moxie_i
		_ = e
		var i int32 = int32(__moxie_i)
		_ = i
		be := fseBaselineEntry{bits: e.bits, base: e.base}
		_ = be
		if e.sym < literalLengthOffset {
			be.baseline = uint32(e.sym)
			be.basebits = 0
		} else {
			if e.sym > 35 {
				return r.makeError(off, moxierun.Lit("FSE baseline symbol overflow"))
			}
			idx := e.sym - literalLengthOffset
			_ = idx
			llb := _literalLengthBase()
			_ = llb
			basebits := llb[idx]
			_ = basebits
			be.baseline = basebits & 0xffffff
			be.basebits = uint8(basebits >> 24)
		}
		baselineTable[i] = be
	}
	return nil
}

func (r *Reader) makeOffsetBaselineFSE(off int32, fseTable []fseEntry, baselineTable []fseBaselineEntry) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).makeOffsetBaselineFSE called on nil"))
	}
	for __moxie_i, e := range fseTable {
		_ = __moxie_i
		_ = e
		var i int32 = int32(__moxie_i)
		_ = i
		be := fseBaselineEntry{bits: e.bits, base: e.base}
		_ = be
		if e.sym > 31 {
			return r.makeError(off, moxierun.Lit("FSE offset symbol overflow"))
		}

		be.baseline = 1 << e.sym
		if e.sym >= 2 {
			be.baseline -= 3
		}
		be.basebits = e.sym
		baselineTable[i] = be
	}
	return nil
}

var matchLengthOffset uint8 = 32

func (r *Reader) makeMatchBaselineFSE(off int32, fseTable []fseEntry, baselineTable []fseBaselineEntry) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).makeMatchBaselineFSE called on nil"))
	}
	for __moxie_i, e := range fseTable {
		_ = __moxie_i
		_ = e
		var i int32 = int32(__moxie_i)
		_ = i
		be := fseBaselineEntry{bits: e.bits, base: e.base}
		_ = be
		if e.sym < matchLengthOffset {
			be.baseline = uint32(e.sym) + 3
			be.basebits = 0
		} else {
			if e.sym > 52 {
				return r.makeError(off, moxierun.Lit("FSE baseline symbol overflow"))
			}
			idx := e.sym - matchLengthOffset
			_ = idx
			mlb := _matchLengthBase()
			_ = mlb
			basebits := mlb[idx]
			_ = basebits
			be.baseline = basebits & 0xffffff
			be.basebits = uint8(basebits >> 24)
		}
		baselineTable[i] = be
	}
	return nil
}

var literalLengthBaseTbl []uint32

var matchLengthBaseTbl []uint32

var predefinedLiteralTableTbl []fseBaselineEntry

var predefinedOffsetTableTbl []fseBaselineEntry

var predefinedMatchTableTbl []fseBaselineEntry

func init() {
	literalLengthBaseTbl = []uint32{16 | (1 << 24), 18 | (1 << 24), 20 | (1 << 24), 22 | (1 << 24), 24 | (2 << 24), 28 | (2 << 24), 32 | (3 << 24), 40 | (3 << 24), 48 | (4 << 24), 64 | (6 << 24), 128 | (7 << 24), 256 | (8 << 24), 512 | (9 << 24), 1024 | (10 << 24), 2048 | (11 << 24), 4096 | (12 << 24), 8192 | (13 << 24), 16384 | (14 << 24), 32768 | (15 << 24), 65536 | (16 << 24)}
	matchLengthBaseTbl = []uint32{35 | (1 << 24), 37 | (1 << 24), 39 | (1 << 24), 41 | (1 << 24), 43 | (2 << 24), 47 | (2 << 24), 51 | (3 << 24), 59 | (3 << 24), 67 | (4 << 24), 83 | (4 << 24), 99 | (5 << 24), 131 | (7 << 24), 259 | (8 << 24), 515 | (9 << 24), 1027 | (10 << 24), 2051 | (11 << 24), 4099 | (12 << 24), 8195 | (13 << 24), 16387 | (14 << 24), 32771 | (15 << 24), 65539 | (16 << 24)}
	predefinedLiteralTableTbl = []fseBaselineEntry{{0, 0, 4, 0}, {0, 0, 4, 16}, {1, 0, 5, 32}, {3, 0, 5, 0}, {4, 0, 5, 0}, {6, 0, 5, 0}, {7, 0, 5, 0}, {9, 0, 5, 0}, {10, 0, 5, 0}, {12, 0, 5, 0}, {14, 0, 6, 0}, {16, 1, 5, 0}, {20, 1, 5, 0}, {22, 1, 5, 0}, {28, 2, 5, 0}, {32, 3, 5, 0}, {48, 4, 5, 0}, {64, 6, 5, 32}, {128, 7, 5, 0}, {256, 8, 6, 0}, {1024, 10, 6, 0}, {4096, 12, 6, 0}, {0, 0, 4, 32}, {1, 0, 4, 0}, {2, 0, 5, 0}, {4, 0, 5, 32}, {5, 0, 5, 0}, {7, 0, 5, 32}, {8, 0, 5, 0}, {10, 0, 5, 32}, {11, 0, 5, 0}, {13, 0, 6, 0}, {16, 1, 5, 32}, {18, 1, 5, 0}, {22, 1, 5, 32}, {24, 2, 5, 0}, {32, 3, 5, 32}, {40, 3, 5, 0}, {64, 6, 4, 0}, {64, 6, 4, 16}, {128, 7, 5, 32}, {512, 9, 6, 0}, {2048, 11, 6, 0}, {0, 0, 4, 48}, {1, 0, 4, 16}, {2, 0, 5, 32}, {3, 0, 5, 32}, {5, 0, 5, 32}, {6, 0, 5, 32}, {8, 0, 5, 32}, {9, 0, 5, 32}, {11, 0, 5, 32}, {12, 0, 5, 32}, {15, 0, 6, 0}, {18, 1, 5, 32}, {20, 1, 5, 32}, {24, 2, 5, 32}, {28, 2, 5, 32}, {40, 3, 5, 32}, {48, 4, 5, 32}, {65536, 16, 6, 0}, {32768, 15, 6, 0}, {16384, 14, 6, 0}, {8192, 13, 6, 0}}
	predefinedOffsetTableTbl = []fseBaselineEntry{{1, 0, 5, 0}, {61, 6, 4, 0}, {509, 9, 5, 0}, {32765, 15, 5, 0}, {2097149, 21, 5, 0}, {5, 3, 5, 0}, {125, 7, 4, 0}, {4093, 12, 5, 0}, {262141, 18, 5, 0}, {8388605, 23, 5, 0}, {29, 5, 5, 0}, {253, 8, 4, 0}, {16381, 14, 5, 0}, {1048573, 20, 5, 0}, {1, 2, 5, 0}, {125, 7, 4, 16}, {2045, 11, 5, 0}, {131069, 17, 5, 0}, {4194301, 22, 5, 0}, {13, 4, 5, 0}, {253, 8, 4, 16}, {8189, 13, 5, 0}, {524285, 19, 5, 0}, {2, 1, 5, 0}, {61, 6, 4, 16}, {1021, 10, 5, 0}, {65533, 16, 5, 0}, {268435453, 28, 5, 0}, {134217725, 27, 5, 0}, {67108861, 26, 5, 0}, {33554429, 25, 5, 0}, {16777213, 24, 5, 0}}
	predefinedMatchTableTbl = []fseBaselineEntry{{3, 0, 6, 0}, {4, 0, 4, 0}, {5, 0, 5, 32}, {6, 0, 5, 0}, {8, 0, 5, 0}, {9, 0, 5, 0}, {11, 0, 5, 0}, {13, 0, 6, 0}, {16, 0, 6, 0}, {19, 0, 6, 0}, {22, 0, 6, 0}, {25, 0, 6, 0}, {28, 0, 6, 0}, {31, 0, 6, 0}, {34, 0, 6, 0}, {37, 1, 6, 0}, {41, 1, 6, 0}, {47, 2, 6, 0}, {59, 3, 6, 0}, {83, 4, 6, 0}, {131, 7, 6, 0}, {515, 9, 6, 0}, {4, 0, 4, 16}, {5, 0, 4, 0}, {6, 0, 5, 32}, {7, 0, 5, 0}, {9, 0, 5, 32}, {10, 0, 5, 0}, {12, 0, 6, 0}, {15, 0, 6, 0}, {18, 0, 6, 0}, {21, 0, 6, 0}, {24, 0, 6, 0}, {27, 0, 6, 0}, {30, 0, 6, 0}, {33, 0, 6, 0}, {35, 1, 6, 0}, {39, 1, 6, 0}, {43, 2, 6, 0}, {51, 3, 6, 0}, {67, 4, 6, 0}, {99, 5, 6, 0}, {259, 8, 6, 0}, {4, 0, 4, 32}, {4, 0, 4, 48}, {5, 0, 4, 16}, {7, 0, 5, 32}, {8, 0, 5, 32}, {10, 0, 5, 32}, {11, 0, 5, 32}, {14, 0, 6, 0}, {17, 0, 6, 0}, {20, 0, 6, 0}, {23, 0, 6, 0}, {26, 0, 6, 0}, {29, 0, 6, 0}, {32, 0, 6, 0}, {65539, 16, 6, 0}, {32771, 15, 6, 0}, {16387, 14, 6, 0}, {8195, 13, 6, 0}, {4099, 12, 6, 0}, {2051, 11, 6, 0}, {1027, 10, 6, 0}}
}

func _literalLengthBase() (r []uint32) { return literalLengthBaseTbl }

func _matchLengthBase() (r []uint32) { return matchLengthBaseTbl }

func _predefinedLiteralTable() (r []fseBaselineEntry) {
	return predefinedLiteralTableTbl
}

func _predefinedOffsetTable() (r []fseBaselineEntry) {
	return predefinedOffsetTableTbl
}

func _predefinedMatchTable() (r []fseBaselineEntry) {
	return predefinedMatchTableTbl
}

//mxtogo:generated stringer
func (v fseEntry) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v fseBaselineEntry) String() string {
	return string(moxierun.Render(v))
}
