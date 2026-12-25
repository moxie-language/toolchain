package secp256k1

import "moxieout/moxierun"

var bytepoints []byte

var bytePointTable [][]JacobianPoint

var bytePointsLoaded bool

func getBytePointTable() (out [][]JacobianPoint) {
	if !bytePointsLoaded {
		initBytePointTable()
	}
	return bytePointTable
}

func initBytePointTable() {

	bytePointTable = make([][]JacobianPoint, 32)
	for i := int32(0); i < 32; i++ {
		bytePointTable[i] = make([]JacobianPoint, 256)
		loadBytePointRow(i)
	}
	bytePointsLoaded = true
}

func loadBytePointRow(row int32) {
	base := row * 256 * 64
	_ = base
	for j := int32(0); j < 256; j++ {
		off := base + j*64
		_ = off
		bytePointTable[row][j].X.SetByteSlice(moxierun.Reslice(bytepoints, int32(off), int32(off+32)))
		bytePointTable[row][j].Y.SetByteSlice(moxierun.Reslice(bytepoints, int32(off+32), int32(off+64)))
		bytePointTable[row][j].Z.SetInt(1)
	}
}
