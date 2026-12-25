package tzdata

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/syscall"
)

func registerLoadFromEmbeddedTZData(func([]byte) ([]byte, error)) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname registerLoadFromEmbeddedTZData is not implemented"))
}

func init() { registerLoadFromEmbeddedTZData(loadFromEmbeddedTZData) }

func get4s(s []byte) (rn int32) {
	if int32(len(s)) < 4 {
		return 0
	}
	return int32(s[0]) | int32(s[1])<<8 | int32(s[2])<<16 | int32(s[3])<<24
}

func get2s(s []byte) (rn int32) {
	if int32(len(s)) < 2 {
		return 0
	}
	return int32(s[0]) | int32(s[1])<<8
}

func loadFromEmbeddedTZData(name []byte) (rb []byte, rerr error) {
	var (
		zecheader   int32 = 0x06054b50
		zcheader    int32 = 0x02014b50
		ztailsize   int32 = 22
		zheadersize int32 = 30
		zheader     int32 = 0x04034b50
	)
	_ = zecheader
	_ = zcheader
	_ = ztailsize
	_ = zheadersize
	_ = zheader
	_ = zecheader
	_ = zheadersize

	z := zipdata
	_ = z
	var idx int32 = int32(len(z)) - ztailsize
	_ = idx
	n := get2s(moxierun.Reslice(z, int32(idx+10), int32(len(z))))
	_ = n
	idx = get4s(moxierun.Reslice(z, int32(idx+16), int32(len(z))))
	for i := int32(0); i < n; i++ {

		if get4s(moxierun.Reslice(z, int32(idx), int32(len(z)))) != zcheader {
			break
		}
		meth := get2s(moxierun.Reslice(z, int32(idx+10), int32(len(z))))
		_ = meth
		size := get4s(moxierun.Reslice(z, int32(idx+24), int32(len(z))))
		_ = size
		namelen := get2s(moxierun.Reslice(z, int32(idx+28), int32(len(z))))
		_ = namelen
		xlen := get2s(moxierun.Reslice(z, int32(idx+30), int32(len(z))))
		_ = xlen
		fclen := get2s(moxierun.Reslice(z, int32(idx+32), int32(len(z))))
		_ = fclen
		off := get4s(moxierun.Reslice(z, int32(idx+42), int32(len(z))))
		_ = off
		zname := moxierun.Reslice(z, int32(idx+46), int32(idx+46+namelen))
		_ = zname
		idx += 46 + namelen + xlen + fclen
		if !moxierun.BytesEqual(zname, name) {
			continue
		}
		if meth != 0 {
			return moxierun.Lit(""), errors.New(moxierun.ConcatN([][]byte{moxierun.Lit("unsupported compression for "), []byte(name), moxierun.Lit(" in embedded tzdata")}))
		}

		idx = off
		if get4s(moxierun.Reslice(z, int32(idx), int32(len(z)))) != zheader || get2s(moxierun.Reslice(z, int32(idx+8), int32(len(z)))) != meth || get2s(moxierun.Reslice(z, int32(idx+26), int32(len(z)))) != namelen || !moxierun.BytesEqual(moxierun.Reslice(z, int32(idx+30), int32(idx+30+namelen)), name) {
			return moxierun.Lit(""), errors.New(moxierun.Lit("corrupt embedded tzdata"))
		}
		xlen = get2s(moxierun.Reslice(z, int32(idx+28), int32(len(z))))
		idx += 30 + namelen + xlen
		return []byte(moxierun.Reslice(z, int32(idx), int32(idx+size))), nil
	}
	return moxierun.Lit(""), func() error {
		__moxie_iface := syscall.ENOENT
		return &__moxie_iface
	}()
}
