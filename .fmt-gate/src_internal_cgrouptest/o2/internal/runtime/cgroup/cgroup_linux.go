package cgroup

import (
	"moxieout/internal/bytealg"
	"moxieout/internal/runtime/strconv"
	"moxieout/internal/runtime/syscall"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

var ErrNoCgroup error

var errMalformedFile error

var _cgroupInitDone bool

func initCgroup() {
	if _cgroupInitDone {
		return
	}
	_cgroupInitDone = true
	ErrNoCgroup = stringError(moxierun.Lit("not in a cgroup"))
	errMalformedFile = stringError(moxierun.Lit("malformed file"))
}

var _PATH_MAX int32 = 4096

var escapedPathMax int32 = 4 * _PATH_MAX

var ParseSize int32 = 4 * escapedPathMax

var PathSize int32 = _PATH_MAX

var ScratchSize int32 = PathSize + ParseSize

var v2MaxFile = moxierun.Lit("/cpu.max\x00")

var v1QuotaFile = moxierun.Lit("/cpu.cfs_quota_us\x00")

var v1PeriodFile = moxierun.Lit("/cpu.cfs_period_us\x00")

type Version int32

const (
	VersionUnknown Version = 0
	V1                     = Version(1)
	V2                     = Version(2)
)

type CPU struct {
	version  Version
	quotaFD  int32
	periodFD int32
}

func (c *CPU) Close() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cgroup.(*CPU).Close called on nil"))
	}
	switch c.version {
	case V1:
		syscall.Close(c.quotaFD)
		syscall.Close(c.periodFD)
	case V2:
		syscall.Close(c.quotaFD)
	default:
		throw(moxierun.Lit("impossible cgroup version"))
	}
}

func checkBufferSize(s []byte, size int32) {
	if int32(len(s)) != size {
		moxierun.Println(moxierun.Lit("runtime: cgroup buffer length"), int32(len(s)), moxierun.Lit("want"), size)
		throw(moxierun.Lit("runtime: cgroup invalid buffer length"))
	}
}

func OpenCPU(scratch []byte) (out CPU, res error) {
	initCgroup()
	checkBufferSize(scratch, ScratchSize)
	base := moxierun.Reslice(scratch, int32(0), int32(PathSize))
	_ = base
	scratch2 := moxierun.Reslice(scratch, int32(PathSize), int32(len(scratch)))
	_ = scratch2
	n, version, err := FindCPU(base, scratch2)
	_ = n
	_ = version
	_ = err
	if err != nil {
		return CPU{}, err
	}
	switch version {
	case 1:
		n2 := mxutil.CopyAt(base, n, v1QuotaFile)
		path := moxierun.Reslice(base, int32(0), int32(n+n2))
		quotaFD, errno := syscall.Open(&path[0], syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
		if errno != 0 {

			return CPU{}, errSyscallFailed
		}
		n2 = mxutil.CopyAt(base, n, v1PeriodFile)
		path = moxierun.Reslice(base, int32(0), int32(n+n2))
		periodFD, errno := syscall.Open(&path[0], syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
		if errno != 0 {

			return CPU{}, errSyscallFailed
		}
		c := CPU{version: 1, quotaFD: quotaFD, periodFD: periodFD}
		return c, nil
	case 2:
		n2 := mxutil.CopyAt(base, n, v2MaxFile)
		path := moxierun.Reslice(base, int32(0), int32(n+n2))
		maxFD, errno := syscall.Open(&path[0], syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
		if errno != 0 {

			return CPU{}, errSyscallFailed
		}
		c := CPU{version: 2, quotaFD: maxFD, periodFD: -1}
		return c, nil
	default:
		throw(moxierun.Lit("impossible cgroup version"))
		moxierun.Fatal(moxierun.Lit("unreachable"))
	}
	panic("moxie: unreachable")
}

func ReadCPULimit(c CPU) (out float64, res bool, ret error) {
	initCgroup()
	switch c.version {
	case 1:
		quota, err := readV1Number(c.quotaFD)
		if err != nil {
			return 0, false, errMalformedFile
		}
		if quota < 0 {

			return 0, false, nil
		}
		period, err := readV1Number(c.periodFD)
		if err != nil {
			return 0, false, errMalformedFile
		}
		return float64(quota) / float64(period), true, nil
	case 2:

		return readV2Limit(c.quotaFD)
	default:
		throw(moxierun.Lit("impossible cgroup version"))
		moxierun.Fatal(moxierun.Lit("unreachable"))
	}
	panic("moxie: unreachable")
}

func readV1Number(fd int32) (out int64, res error) {

	b := make([]byte, 64)
	_ = b
	n, errno := syscall.Pread(fd, b, 0)
	_ = n
	_ = errno
	if errno != 0 {
		return 0, errSyscallFailed
	}
	if n == int32(len(b)) {
		return 0, errMalformedFile
	}
	buf := moxierun.Reslice(b, int32(0), int32(n))
	_ = buf
	return parseV1Number(buf)
}

func parseV1Number(buf []byte) (out int64, res error) {

	i := bytealg.IndexByte(buf, '\n')
	_ = i
	if i < 0 {
		return 0, errMalformedFile
	}
	buf = moxierun.Resize(buf, i)
	val, ok := strconv.Atoi64(buf)
	_ = val
	_ = ok
	if !ok {
		return 0, errMalformedFile
	}
	return val, nil
}

func readV2Limit(fd int32) (out float64, res bool, ret error) {

	b := make([]byte, 64)
	_ = b
	n, errno := syscall.Pread(fd, b, 0)
	_ = n
	_ = errno
	if errno != 0 {
		return 0, false, errSyscallFailed
	}
	if n == int32(len(b)) {
		return 0, false, errMalformedFile
	}
	buf := moxierun.Reslice(b, int32(0), int32(n))
	_ = buf
	return parseV2Limit(buf)
}

func parseV2Limit(buf []byte) (out float64, res bool, ret error) {
	i := bytealg.IndexByte(buf, ' ')
	_ = i
	if i < 0 {
		return 0, false, errMalformedFile
	}
	quotaStr := moxierun.Reslice(buf, int32(0), int32(i))
	_ = quotaStr
	if bytealg.Compare(quotaStr, moxierun.Lit("max")) == 0 {

		return 0, false, nil
	}
	periodStr := moxierun.Reslice(buf, int32(i+1), int32(len(buf)))
	_ = periodStr

	i = bytealg.IndexByte(periodStr, '\n')
	if i < 0 {
		return 0, false, errMalformedFile
	}
	periodStr = moxierun.Resize(periodStr, i)
	quota, ok := strconv.Atoi64(quotaStr)
	_ = quota
	_ = ok
	if !ok {
		return 0, false, errMalformedFile
	}
	period, ok := strconv.Atoi64(periodStr)
	_ = period
	_ = ok
	if !ok {
		return 0, false, errMalformedFile
	}
	return float64(quota) / float64(period), true, nil
}

func FindCPU(buf []byte, scratch []byte) (out int32, res Version, ret error) {
	initCgroup()
	checkBufferSize(buf, PathSize)
	checkBufferSize(scratch, ParseSize)

	n, err := FindCPUMountPoint(buf, scratch)
	_ = n
	_ = err
	if err != nil {
		return 0, 0, err
	}

	n2, version, err := FindCPURelativePath(moxierun.Reslice(buf, int32(n), int32(len(buf))), scratch)
	_ = n2
	_ = version
	_ = err
	if err != nil {
		return 0, 0, err
	}
	n += n2
	return n, version, nil
}

func FindCPURelativePath(buf []byte, scratch []byte) (out int32, res Version, ret error) {
	initCgroup()
	path := moxierun.Lit("/proc/self/cgroup\x00")
	_ = path
	fd, errno := syscall.Open(&path[0], syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	_ = fd
	_ = errno
	if errno == uintptr(syscall.ENOENT) {
		return 0, 0, ErrNoCgroup
	} else if errno != 0 {
		return 0, 0, errSyscallFailed
	}

	n, version, err := parseCPURelativePath(fd, syscall.Read, buf, scratch)
	_ = n
	_ = version
	_ = err
	if err != nil {
		syscall.Close(fd)
		return 0, 0, err
	}
	syscall.Close(fd)
	return n, version, nil
}

func parseCPURelativePath(fd int32, read func(rfd int32, b []byte) (int32, uintptr), buf []byte, scratch []byte) (out int32, res Version, ret error) {

	l := newLineReader(fd, scratch, read)
	_ = l
	var n int32 = 0
	_ = n
	for {
		err := l.next()
		_ = err
		if err == errIncompleteLine {

			return 0, 0, err
		} else if err == errEOF {
			break
		} else if err != nil {
			return 0, 0, err
		}
		line := l.line()
		_ = line

		i := bytealg.IndexByte(line, ':')
		_ = i
		if i < 0 {
			return 0, 0, errMalformedFile
		}
		hierarchy := moxierun.Reslice(line, int32(0), int32(i))
		_ = hierarchy
		line = moxierun.Reslice(line, int32(i+1), int32(len(line)))
		i = bytealg.IndexByte(line, ':')
		if i < 0 {
			return 0, 0, errMalformedFile
		}
		controllers := moxierun.Reslice(line, int32(0), int32(i))
		_ = controllers
		line = moxierun.Reslice(line, int32(i+1), int32(len(line)))
		path := line
		_ = path
		if moxierun.BytesEqual(hierarchy, moxierun.Lit("0")) {

			n = int32(copy(buf, path))

		} else {

			if containsCPU(controllers) {

				return int32(copy(buf, path)), V1, nil
			}
		}
	}
	if n == 0 {

		return 0, 0, ErrNoCgroup
	}

	return n, V2, nil
}

func containsCPU(b []byte) (out bool) {
	for int32(len(b)) > 0 {
		i := bytealg.IndexByte(b, ',')
		_ = i
		if i < 0 {

			return moxierun.BytesEqual(b, moxierun.Lit("cpu"))
		}
		curr := moxierun.Reslice(b, int32(0), int32(i))
		_ = curr
		rest := moxierun.Reslice(b, int32(i+1), int32(len(b)))
		_ = rest
		if moxierun.BytesEqual(curr, moxierun.Lit("cpu")) {
			return true
		}
		b = rest
	}
	return false
}

func FindCPUMountPoint(buf []byte, scratch []byte) (out int32, res error) {
	initCgroup()
	checkBufferSize(buf, PathSize)
	checkBufferSize(scratch, ParseSize)
	path := moxierun.Lit("/proc/self/mountinfo\x00")
	_ = path
	fd, errno := syscall.Open(&path[0], syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	_ = fd
	_ = errno
	if errno == uintptr(syscall.ENOENT) {
		return 0, ErrNoCgroup
	} else if errno != 0 {
		return 0, errSyscallFailed
	}
	n, err := parseCPUMount(fd, syscall.Read, buf, scratch)
	_ = n
	_ = err
	if err != nil {
		syscall.Close(fd)
		return 0, err
	}
	syscall.Close(fd)
	return n, nil
}

func parseCPUMount(fd int32, read func(rfd int32, b []byte) (int32, uintptr), buf []byte, scratch []byte) (out int32, res error) {

	l := newLineReader(fd, scratch, read)
	_ = l
	var n int32 = 0
	_ = n
	for {

		err := l.next()
		_ = err
		if err == errIncompleteLine {

		} else if err == errEOF {
			break
		} else if err != nil {
			return 0, err
		}
		line := l.line()
		_ = line
		for __moxie_i := int32(0); __moxie_i < int32(4); __moxie_i++ {
			idx := bytealg.IndexByte(line, ' ')
			_ = idx
			if idx < 0 {
				return 0, errMalformedFile
			}
			line = moxierun.Reslice(line, int32(idx+1), int32(len(line)))
		}

		i := bytealg.IndexByte(line, ' ')
		_ = i
		if i < 0 {
			return 0, errMalformedFile
		}
		mnt := moxierun.Reslice(line, int32(0), int32(i))
		_ = mnt
		line = moxierun.Reslice(line, int32(i+1), int32(len(line)))

		for {
			i = bytealg.IndexByte(line, ' ')
			if i < 0 {
				return 0, errMalformedFile
			}
			if i+3 >= int32(len(line)) {
				return 0, errMalformedFile
			}
			delim := moxierun.Reslice(line, int32(i), int32(i+3))
			_ = delim
			if moxierun.BytesEqual(delim, moxierun.Lit(" - ")) {
				line = moxierun.Reslice(line, int32(i+3), int32(len(line)))
				break
			}
			line = moxierun.Reslice(line, int32(i+1), int32(len(line)))
		}

		i = bytealg.IndexByte(line, ' ')
		if i < 0 {
			return 0, errMalformedFile
		}
		ftype := moxierun.Reslice(line, int32(0), int32(i))
		_ = ftype
		line = moxierun.Reslice(line, int32(i+1), int32(len(line)))
		if !moxierun.BytesEqual(ftype, moxierun.Lit("cgroup")) && !moxierun.BytesEqual(ftype, moxierun.Lit("cgroup2")) {
			continue
		}

		if moxierun.BytesEqual(ftype, moxierun.Lit("cgroup2")) {

			n, err = unescapePath(buf, mnt)
			if err != nil {

				return n, err
			}

			continue
		}

		i = bytealg.IndexByte(line, ' ')
		if i < 0 {
			return 0, errMalformedFile
		}

		line = moxierun.Reslice(line, int32(i+1), int32(len(line)))

		superOpt := line
		_ = superOpt

		if containsCPU(superOpt) {

			return unescapePath(buf, mnt)
		}
	}
	if n == 0 {

		return 0, ErrNoCgroup
	}
	return n, nil
}

var errInvalidEscape = stringError(moxierun.Lit("invalid path escape sequence"))

func unescapePath(buf []byte, in []byte) (out int32, res error) {

	if int32(len(buf)) < int32(len(in)) {
		throw(moxierun.Lit("output too small"))
	}
	var outi, ini int32
	_ = outi
	_ = ini
	for ini < int32(len(in)) {
		c := in[ini]
		_ = c
		if c != '\\' {
			buf[outi] = c
			outi++
			ini++
			continue
		}

		if ini+3 >= int32(len(in)) {
			return outi, func() error {
				__moxie_iface := errInvalidEscape
				return &__moxie_iface
			}()
		}
		var outc byte
		_ = outc
		for i := int32(0); i < int32(3); i++ {
			dig := in[ini+1+i]
			_ = dig
			if dig < '0' || dig > '9' {
				return outi, func() error {
					__moxie_iface := errInvalidEscape
					return &__moxie_iface
				}()
			}
			outc *= 8
			outc += dig - '0'
		}
		buf[outi] = outc
		outi++
		ini += 4
	}
	return outi, nil
}

//mxtogo:generated stringer
func (v CPU) String() string {
	return string(moxierun.Render(v))
}
