package os

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/syscall"
	"unsafe"
)

type dirInfo struct {
	nbuf int32
	bufp int32
	buf  []byte
}

var blockSize = 8192 - 2*unsafe.Sizeof(int32(0))

func (d *dirInfo) close() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*dirInfo).close called on nil"))
	}
}

func (f *File) readdir(n int32, mode readdirMode) (names [][]byte, dirents []DirEntry, infos []FileInfo, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).readdir called on nil"))
	}

	if f.dirinfo == nil {
		f.dirinfo = &dirInfo{buf: make([]byte, blockSize)}
	}
	d := f.dirinfo
	_ = d

	if n == 0 {
		n = -1
	}
	var errno error
	_ = errno
	var buf []byte
	_ = buf
	var reclen uint64
	_ = reclen
	var ok bool
	_ = ok
	var rec []byte
	_ = rec
	var ino uint64
	_ = ino
	var namlen uint64
	_ = namlen
	var name []byte
	_ = name
	var de DirEntry
	_ = de
	var info FileInfo
	_ = info
	for n != 0 {

		if d.bufp >= d.nbuf {
			d.bufp = 0
			d.nbuf, errno = syscall.ReadDirent(syscallFd(moxierun.Assert[unixFileHandle](f.handle)), d.buf)
			if d.nbuf < 0 {
				errno = handleSyscallError(errno)
			}
			if errno != nil {
				return moxierun.Clone(names), moxierun.Clone(dirents), moxierun.Clone(infos), &PathError{Op: moxierun.Lit("readdirent"), Path: []byte(f.name), Err: errno}
			}
			if d.nbuf <= 0 {
				break
			}
		}

		buf = moxierun.Reslice(d.buf, int32(d.bufp), int32(d.nbuf))
		reclen, ok = direntReclen(buf)
		if !ok || reclen > uint64(int32(len(buf))) {
			break
		}
		rec = moxierun.Reslice(buf, int32(0), int32(reclen))
		d.bufp += int32(reclen)
		ino, ok = direntIno(rec)
		if !ok {
			break
		}
		if ino == 0 {
			continue
		}
		var namoff = uint64(syscall.DirentNameOff)
		_ = namoff
		namlen, ok = direntNamlen(rec)
		if !ok || namoff+namlen > uint64(int32(len(rec))) {
			break
		}
		name = moxierun.Reslice(rec, int32(namoff), int32(namoff+namlen))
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
		if n > 0 {

			n--
		}
		if mode == readdirName {
			names = moxierun.Push(names, name)
		} else if mode == readdirDirEntry {
			de, err = newUnixDirent(f.name, name, direntType(rec))
			if IsNotExist(err) {

				continue
			}
			if err != nil {
				return nil, moxierun.Clone(dirents), nil, err
			}
			dirents = moxierun.Push(dirents, de)
		} else {
			info, err = Lstat(moxierun.ConcatN([][]byte{[]byte(f.name), moxierun.Lit("/"), []byte(name)}))
			if IsNotExist(err) {

				continue
			}
			if err != nil {
				return nil, nil, moxierun.Clone(infos), err
			}
			infos = moxierun.Push(infos, info)
		}
	}
	if n > 0 && int32(len(names))+int32(len(dirents))+int32(len(infos)) == 0 {
		return nil, nil, nil, io.EOF
	}
	return moxierun.Clone(names), moxierun.Clone(dirents), moxierun.Clone(infos), nil
}

func readInt(b []byte, off uintptr, size uintptr) (u uint64, ok bool) {
	if int32(len(b)) < int32(off+size) {
		return 0, false
	}
	if isBigEndian {
		return readIntBE(moxierun.Reslice(b, int32(off), int32(len(b))), size), true
	}
	return readIntLE(moxierun.Reslice(b, int32(off), int32(len(b))), size), true
}

func readIntBE(b []byte, size uintptr) (rn uint64) {
	switch size {
	case 1:
		return uint64(b[0])
	case 2:
		_ = b[1]
		return uint64(b[1]) | uint64(b[0])<<8
	case 4:
		_ = b[3]
		return uint64(b[3]) | uint64(b[2])<<8 | uint64(b[1])<<16 | uint64(b[0])<<24
	case 8:
		_ = b[7]
		return uint64(b[7]) | uint64(b[6])<<8 | uint64(b[5])<<16 | uint64(b[4])<<24 | uint64(b[3])<<32 | uint64(b[2])<<40 | uint64(b[1])<<48 | uint64(b[0])<<56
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
		_ = b[1]
		return uint64(b[0]) | uint64(b[1])<<8
	case 4:
		_ = b[3]
		return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24
	case 8:
		_ = b[7]
		return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 | uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
	default:
		moxierun.Fatal(moxierun.Lit("syscall: readInt with unsupported size"))
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v dirInfo) String() string {
	return string(moxierun.Render(v))
}
