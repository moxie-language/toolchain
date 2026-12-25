package time

import (
	"moxieout/errors"
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
)

func initRegisterLoadFromEmbeddedTZData(f func([]byte) ([]byte, error)) {
	loadFromEmbeddedTZData = f
}

var loadFromEmbeddedTZData func(zipname []byte) ([]byte, error)

var maxFileSize int32 = 10 << 20

type fileSizeError struct {
	name []byte
}

func (f fileSizeError) Error() (rs string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("time: file "), []byte(f.name), moxierun.Lit(" is too large")}))
}

func (f fileSizeError) String() (rs string) { return string(f.Error()) }

var seekStart int32 = 0

var seekCurrent int32 = 1

var seekEnd int32 = 2

type dataIO struct {
	p     []byte
	error bool
}

func (d *dataIO) read(n int32) (rb []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*dataIO).read called on nil"))
	}
	if int32(len(d.p)) < n {
		d.p = nil
		d.error = true
		return nil
	}
	p := moxierun.Reslice(d.p, int32(0), int32(n))
	_ = p
	d.p = moxierun.Reslice(d.p, int32(n), int32(len(d.p)))
	return []byte(p)
}

func (d *dataIO) big4() (n uint32, ok bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*dataIO).big4 called on nil"))
	}
	p := d.read(4)
	_ = p
	if int32(len(p)) < 4 {
		d.error = true
		return 0, false
	}
	return uint32(p[3]) | uint32(p[2])<<8 | uint32(p[1])<<16 | uint32(p[0])<<24, true
}

func (d *dataIO) big8() (n uint64, ok bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*dataIO).big8 called on nil"))
	}
	n1, ok1 := d.big4()
	_ = n1
	_ = ok1
	n2, ok2 := d.big4()
	_ = n2
	_ = ok2
	if !ok1 || !ok2 {
		d.error = true
		return 0, false
	}
	return (uint64(n1) << 32) | uint64(n2), true
}

func (d *dataIO) byte() (n byte, ok bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*dataIO).byte called on nil"))
	}
	p := d.read(1)
	_ = p
	if int32(len(p)) < 1 {
		d.error = true
		return 0, false
	}
	return p[0], true
}

func (d *dataIO) rest() (rb []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*dataIO).rest called on nil"))
	}
	r := d.p
	_ = r
	d.p = nil
	return []byte(r)
}

func byteString(p []byte) (rb []byte) {
	if i := bytealg.IndexByte(p, 0); i != -1 {
		p = moxierun.Resize(p, i)
	}
	return []byte([]byte(p))
}

var errBadData error

func LoadLocationFromTZData(name []byte, data []byte) (rlocation *Location, rerr error) {
	d := dataIO{data, false}
	_ = d

	if magic := d.read(4); !moxierun.BytesEqual([]byte(magic), moxierun.Lit("TZif")) {
		return nil, errBadData
	}

	var version int32
	_ = version
	var p []byte
	_ = p
	if p = d.read(16); int32(len(p)) != 16 {
		return nil, errBadData
	} else {
		switch p[0] {
		case 0:
			version = 1
		case '2':
			version = 2
		case '3':
			version = 3
		default:
			return nil, errBadData
		}
	}

	const (
		NUTCLocal = 0
		NStdWall  = 1
		NLeap     = 2
		NTime     = 3
		NZone     = 4
		NChar     = 5
	)
	_ = NUTCLocal
	_ = NStdWall
	_ = NLeap
	_ = NTime
	_ = NZone
	_ = NChar

	n := make([]int32, 6)
	_ = n
	for i := int32(0); i < 6; i++ {
		nn, ok := d.big4()
		_ = nn
		_ = ok
		if !ok {
			return nil, errBadData
		}
		if uint32(int32(nn)) != nn {
			return nil, errBadData
		}
		n[i] = int32(nn)
	}

	is64 := false
	_ = is64
	if version > 1 {

		skipBytes := n[NTime]*4 + n[NTime] + n[NZone]*6 + n[NChar] + n[NLeap]*8 + n[NStdWall] + n[NUTCLocal]
		_ = skipBytes

		skipBytes += 4 + 16
		d.read(skipBytes)
		is64 = true

		for i := int32(0); i < 6; i++ {
			nn, ok := d.big4()
			_ = nn
			_ = ok
			if !ok {
				return nil, errBadData
			}
			if uint32(int32(nn)) != nn {
				return nil, errBadData
			}
			n[i] = int32(nn)
		}
	}
	var size int32 = 4
	_ = size
	if is64 {
		size = 8
	}

	txtimes := dataIO{d.read(n[NTime] * size), false}
	_ = txtimes

	txzones := d.read(n[NTime])
	_ = txzones

	zonedata := dataIO{d.read(n[NZone] * 6), false}
	_ = zonedata

	abbrev := d.read(n[NChar])
	_ = abbrev

	d.read(n[NLeap] * (size + 4))

	isstd := d.read(n[NStdWall])
	_ = isstd

	isutc := d.read(n[NUTCLocal])
	_ = isutc
	if d.error {

		return nil, errBadData
	}
	var extend []byte
	_ = extend
	rest := d.rest()
	_ = rest
	if int32(len(rest)) > 2 && rest[0] == '\n' && rest[int32(len(rest))-1] == '\n' {
		extend = []byte(moxierun.Reslice(rest, int32(1), int32(int32(len(rest))-1)))
	}

	nzone := n[NZone]
	_ = nzone
	if nzone == 0 {

		return nil, errBadData
	}
	zones := make([]zone, nzone)
	_ = zones
	for __moxie_i := range zones {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		var ok bool
		_ = ok
		var nu uint32
		_ = nu
		if nu, ok = zonedata.big4(); !ok {
			return nil, errBadData
		}
		if uint32(int32(nu)) != nu {
			return nil, errBadData
		}
		zones[i].offset = int32(int32(nu))
		var b byte
		_ = b
		if b, ok = zonedata.byte(); !ok {
			return nil, errBadData
		}
		zones[i].isDST = b != 0
		if b, ok = zonedata.byte(); !ok || int32(b) >= int32(len(abbrev)) {
			return nil, errBadData
		}
		zones[i].name = byteString(moxierun.Reslice(abbrev, int32(b), int32(len(abbrev))))
	}

	tx := make([]zoneTrans, n[NTime])
	_ = tx
	for __moxie_i := range tx {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		var nt int64
		_ = nt
		if !is64 {
			if n4, ok := txtimes.big4(); !ok {
				return nil, errBadData
			} else {
				nt = int64(int32(n4))
			}
		} else {
			if n8, ok := txtimes.big8(); !ok {
				return nil, errBadData
			} else {
				nt = int64(n8)
			}
		}
		tx[i].when = nt
		if int32(txzones[i]) >= int32(len(zones)) {
			return nil, errBadData
		}
		tx[i].index = txzones[i]
		if i < int32(len(isstd)) {
			tx[i].isstd = isstd[i] != 0
		}
		if i < int32(len(isutc)) {
			tx[i].isutc = isutc[i] != 0
		}
	}
	if int32(len(tx)) == 0 {

		tx = moxierun.Push(tx, zoneTrans{when: alpha, index: 0})
	}

	l := &Location{zone: zones, tx: tx, name: name, extend: extend}
	_ = l

	sec, _, _ := runtimeNow()
	_ = sec
	for __moxie_i := range tx {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if tx[i].when <= sec && (i+1 == int32(len(tx)) || sec < tx[i+1].when) {
			l.cacheStart = tx[i].when
			l.cacheEnd = omega
			l.cacheIdx = int32(tx[i].index)
			if i+1 < int32(len(tx)) {
				l.cacheEnd = tx[i+1].when
			} else if int32(len(l.extend)) != 0 {

				if zname, zoff, estart, eend, isDST, ok := tzset(l.extend, l.cacheStart, sec); ok {
					l.cacheStart = estart
					l.cacheEnd = eend

					if zoneIdx := findZone(l.zone, zname, zoff, isDST); zoneIdx != -1 {
						l.cacheIdx = zoneIdx
					} else {

						l.zone = moxierun.Push(l.zone, zone{name: zname, offset: zoff, isDST: isDST})
						l.cacheIdx = int32(int32(len(l.zone))) - 1
					}
				}
			}
			break
		}
	}
	return l, nil
}

func findZone(zones []zone, name []byte, offset int32, isDST bool) (rn int32) {
	for __moxie_i, z := range zones {
		_ = __moxie_i
		_ = z
		var i int32 = int32(__moxie_i)
		_ = i
		if moxierun.BytesEqual(z.name, name) && z.offset == offset && z.isDST == isDST {
			return i
		}
	}
	return -1
}

func loadTzinfoFromDirOrZip(dir []byte, name []byte) (rb []byte, rerr error) {
	if int32(len(dir)) > 4 && moxierun.BytesEqual(moxierun.Reslice(dir, int32(int32(len(dir))-4), int32(len(dir))), moxierun.Lit(".zip")) {
		return loadTzinfoFromZip(dir, name)
	}
	if int32(len(dir)) != 0 {
		name = moxierun.ConcatN([][]byte{[]byte(dir), moxierun.Lit("/"), []byte(name)})
	}
	return readFile(name)
}

func get4(b []byte) (rn int32) {
	if int32(len(b)) < 4 {
		return 0
	}
	return int32(b[0]) | int32(b[1])<<8 | int32(b[2])<<16 | int32(b[3])<<24
}

func get2(b []byte) (rn int32) {
	if int32(len(b)) < 2 {
		return 0
	}
	return int32(b[0]) | int32(b[1])<<8
}

func loadTzinfoFromZip(zipfile []byte, name []byte) (rb []byte, rerr error) {
	fd, err := open(zipfile)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	defer closefd(fd)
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

	buf := make([]byte, ztailsize)
	_ = buf
	if perr := preadn(fd, buf, -ztailsize); perr != nil || get4(buf) != zecheader {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("corrupt zip file "), []byte(zipfile)))
	}
	n := get2(moxierun.Reslice(buf, int32(10), int32(len(buf))))
	_ = n
	size := get4(moxierun.Reslice(buf, int32(12), int32(len(buf))))
	_ = size
	off := get4(moxierun.Reslice(buf, int32(16), int32(len(buf))))
	_ = off
	buf = make([]byte, size)
	if perr := preadn(fd, buf, off); perr != nil {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("corrupt zip file "), []byte(zipfile)))
	}
	for i := int32(0); i < n; i++ {

		if get4(buf) != zcheader {
			break
		}
		meth := get2(moxierun.Reslice(buf, int32(10), int32(len(buf))))
		_ = meth
		csize := get4(moxierun.Reslice(buf, int32(24), int32(len(buf))))
		_ = csize
		namelen := get2(moxierun.Reslice(buf, int32(28), int32(len(buf))))
		_ = namelen
		xlen := get2(moxierun.Reslice(buf, int32(30), int32(len(buf))))
		_ = xlen
		fclen := get2(moxierun.Reslice(buf, int32(32), int32(len(buf))))
		_ = fclen
		coff := get4(moxierun.Reslice(buf, int32(42), int32(len(buf))))
		_ = coff
		zname := moxierun.Reslice(buf, int32(46), int32(46+namelen))
		_ = zname
		buf = moxierun.Reslice(buf, int32(46+namelen+xlen+fclen), int32(len(buf)))
		if !moxierun.BytesEqual([]byte(zname), name) {
			continue
		}
		if meth != 0 {
			return nil, errors.New(moxierun.ConcatN([][]byte{moxierun.Lit("unsupported compression for "), []byte(name), moxierun.Lit(" in "), []byte(zipfile)}))
		}

		buf = make([]byte, zheadersize+namelen)
		if perr := preadn(fd, buf, coff); perr != nil || get4(buf) != zheader || get2(moxierun.Reslice(buf, int32(8), int32(len(buf)))) != meth || get2(moxierun.Reslice(buf, int32(26), int32(len(buf)))) != namelen || !moxierun.BytesEqual([]byte(moxierun.Reslice(buf, int32(30), int32(30+namelen))), name) {
			return nil, errors.New(moxierun.Concat(moxierun.Lit("corrupt zip file "), []byte(zipfile)))
		}
		xlen = get2(moxierun.Reslice(buf, int32(28), int32(len(buf))))
		buf = make([]byte, csize)
		if perr := preadn(fd, buf, coff+30+namelen+xlen); perr != nil {
			return nil, errors.New(moxierun.Concat(moxierun.Lit("corrupt zip file "), []byte(zipfile)))
		}
		return []byte(buf), nil
	}
	return nil, func() error {
		__moxie_iface := syscall.ENOENT
		return &__moxie_iface
	}()
}

var loadTzinfoFromTzdata func(file []byte, name []byte) ([]byte, error)

func loadTzinfo(name []byte, source []byte) (rb []byte, rerr error) {
	if int32(len(source)) >= 6 && moxierun.BytesEqual(moxierun.Reslice(source, int32(int32(len(source))-6), int32(len(source))), moxierun.Lit("tzdata")) {
		return loadTzinfoFromTzdata(source, name)
	}
	return loadTzinfoFromDirOrZip(source, name)
}

func loadLocation(name []byte, sources [][]byte) (z *Location, firstErr error) {
	for _, source := range sources {
		_ = source
		zoneData, err := loadTzinfo(name, source)
		_ = zoneData
		_ = err
		if err == nil {
			if z, err = LoadLocationFromTZData(name, zoneData); err == nil {
				return z, nil
			}
		}
		if firstErr == nil && err != syscall.ENOENT {
			firstErr = err
		}
	}
	if loadFromEmbeddedTZData != nil {
		zoneData, err := loadFromEmbeddedTZData(name)
		_ = zoneData
		_ = err
		if err == nil {
			if z, err = LoadLocationFromTZData(name, []byte(zoneData)); err == nil {
				return z, nil
			}
		}
		if firstErr == nil && err != syscall.ENOENT {
			firstErr = err
		}
	}
	if source, ok := gorootZoneSource(runtime.GOROOT()); ok {
		zoneData, err := loadTzinfo(name, source)
		_ = zoneData
		_ = err
		if err == nil {
			if z, err = LoadLocationFromTZData(name, zoneData); err == nil {
				return z, nil
			}
		}
		if firstErr == nil && err != syscall.ENOENT {
			firstErr = err
		}
	}
	if firstErr != nil {
		return nil, firstErr
	}
	return nil, errors.New(moxierun.Concat(moxierun.Lit("unknown time zone "), []byte(name)))
}

func readFile(name []byte) (rb []byte, rerr error) {
	f, err := open(name)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	defer closefd(f)
	var (
		buf = make([]byte, 4096)
		ret []byte
		n   int32
	)
	_ = buf
	_ = ret
	_ = n

	for {
		n, err = read(f, buf)
		if n > 0 {
			ret = moxierun.Push(ret, moxierun.Reslice(buf, int32(0), int32(n))...)
		}
		if n == 0 || err != nil {
			break
		}
		if int32(len(ret)) > maxFileSize {
			return nil, &fileSizeError{name: name}
		}
	}
	return []byte(ret), err
}

//mxtogo:generated stringer
func (v dataIO) String() string {
	return string(moxierun.Render(v))
}
