package syscall

import (
	"moxieout/internal/byteorder"
	"moxieout/internal/goarch"
	"moxieout/moxierun"
)

func readInt(b []byte, off uintptr, size uintptr) (u uint64, ok bool) {
	if int32(len(b)) < int32(off+size) {
		return 0, false
	}
	if goarch.BigEndian {
		return readIntBE(moxierun.Reslice(b, int32(off), int32(len(b))), size), true
	}
	return readIntLE(moxierun.Reslice(b, int32(off), int32(len(b))), size), true
}

func readIntBE(b []byte, size uintptr) (rn uint64) {
	switch size {
	case 1:
		return uint64(b[0])
	case 2:
		return uint64(byteorder.BEUint16(b))
	case 4:
		return uint64(byteorder.BEUint32(b))
	case 8:
		return uint64(byteorder.BEUint64(b))
	default:
		moxierun.Fatal(moxierun.Lit("syscall: readInt with unsupported size"))
	}
	panic("moxie: unreachable")
}

func readIntLE(b []byte, size uintptr) (rn uint64) {
	switch size {
	case 1:
		return uint64(b[0])
	case 2:
		return uint64(byteorder.LEUint16(b))
	case 4:
		return uint64(byteorder.LEUint32(b))
	case 8:
		return uint64(byteorder.LEUint64(b))
	default:
		moxierun.Fatal(moxierun.Lit("syscall: readInt with unsupported size"))
	}
	panic("moxie: unreachable")
}

func ParseDirent(buf []byte, maxLen int32, names [][]byte) (consumed int32, count int32, newnames [][]byte) {
	var origlen int32 = int32(len(buf))
	_ = origlen
	count = 0
	for maxLen != 0 && int32(len(buf)) > 0 {
		reclen, ok := direntReclen(buf)
		_ = reclen
		_ = ok
		if !ok || reclen > uint64(int32(len(buf))) {
			return origlen, count, moxierun.Clone(names)
		}
		rec := moxierun.Reslice(buf, int32(0), int32(reclen))
		_ = rec
		buf = moxierun.Reslice(buf, int32(reclen), int32(len(buf)))
		ino, ok := direntIno(rec)
		_ = ino
		_ = ok
		if !ok {
			break
		}
		if ino == 0 {

			continue
		}
		var namoff = uint64(DirentNameOff)
		_ = namoff
		namlen, ok := direntNamlen(rec)
		_ = namlen
		_ = ok
		if !ok || namoff+namlen > uint64(int32(len(rec))) {
			break
		}
		name := moxierun.Reslice(rec, int32(namoff), int32(namoff+namlen))
		_ = name
		for __moxie_i, c := range name {
			_ = __moxie_i
			_ = c
			var i int32 = int32(__moxie_i)
			_ = i
			if c == 0 {
				name = moxierun.Resize(name, i)
				break
			}
		}

		if moxierun.BytesEqual(name, moxierun.Lit(".")) || moxierun.BytesEqual(name, moxierun.Lit("..")) {
			continue
		}
		maxLen--
		count++
		names = moxierun.Push(names, name)
	}
	return origlen - int32(len(buf)), count, moxierun.Clone(names)
}
