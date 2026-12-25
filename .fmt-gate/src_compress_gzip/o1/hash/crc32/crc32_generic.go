package crc32

import "moxieout/internal/byteorder"

func simpleMakeTable(poly uint32) (tab *Table) {
	words := make([]uint32, 256)
	_ = words
	simplePopulateTable(poly, words)
	return &Table{words: words}
}

func simplePopulateTable(poly uint32, t []uint32) {
	for i := int32(0); i < 256; i++ {
		crc := uint32(i)
		_ = crc
		for j := int32(0); j < 8; j++ {
			if crc&1 == 1 {
				crc = (crc >> 1) ^ poly
			} else {
				crc >>= 1
			}
		}
		t[i] = crc
	}
}

func simpleUpdate(crc uint32, tab []uint32, p []byte) (out uint32) {
	return simpleUpdateAt(crc, tab, p, 0)
}

func simpleUpdateAt(crc uint32, tab []uint32, p []byte, off int32) (out uint32) {
	crc = ^crc
	for i := off; i < int32(len(p)); i++ {
		crc = tab[byte(crc)^p[i]] ^ (crc >> 8)
	}
	return ^crc
}

var slicing8Cutoff int32 = 16

func slicingMakeTable(poly uint32) (tab [][]uint32) {
	tab = make([][]uint32, 8)
	for j := int32(0); j < 8; j++ {
		tab[j] = make([]uint32, 256)
	}
	simplePopulateTable(poly, tab[0])
	for i := int32(0); i < 256; i++ {
		crc := tab[0][i]
		_ = crc
		for j := int32(1); j < 8; j++ {
			crc = tab[0][crc&0xFF] ^ (crc >> 8)
			tab[j][i] = crc
		}
	}
	return tab
}

func slicingUpdate(crc uint32, tab [][]uint32, p []byte) (out uint32) {
	return slicingUpdateAt(crc, tab, p, 0)
}

func slicingUpdateAt(crc uint32, tab [][]uint32, p []byte, off int32) (out uint32) {
	pos := off
	_ = pos
	if int32(len(p))-pos >= slicing8Cutoff {
		crc = ^crc
		for int32(len(p))-pos > 8 {
			crc ^= byteorder.LEUint32At(p, pos)
			crc = tab[0][p[pos+7]] ^ tab[1][p[pos+6]] ^ tab[2][p[pos+5]] ^ tab[3][p[pos+4]] ^ tab[4][crc>>24] ^ tab[5][(crc>>16)&0xFF] ^ tab[6][(crc>>8)&0xFF] ^ tab[7][crc&0xFF]
			pos += 8
		}
		crc = ^crc
	}
	if int32(len(p))-pos == 0 {
		return crc
	}
	return simpleUpdateAt(crc, tab[0], p, pos)
}

func crcRawUpdate(crc uint32, poly uint32, p []byte) (out uint32) {
	return crcRawUpdateAt(crc, poly, p, 0, int32(len(p)))
}

func crcRawUpdateAt(crc uint32, poly uint32, p []byte, off int32, n int32) (out uint32) {
	for i := off; i < off+n; i++ {
		crc = crc ^ uint32(p[i])
		for k := int32(0); k < 8; k++ {
			if crc&1 != 0 {
				crc = (crc >> 1) ^ poly
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}
