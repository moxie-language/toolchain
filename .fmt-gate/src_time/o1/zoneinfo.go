package time

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

//go:generate env ZONEINFO=$GOROOT/lib/time/zoneinfo.zip go run genzabbrs.go -output zoneinfo_abbrs_windows.go

type Location struct {
	name       []byte
	zone       []zone
	tx         []zoneTrans
	extend     []byte
	cacheStart int64
	cacheEnd   int64
	cacheIdx   int32
}

func (l *Location) cachedZone() (z *zone) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Location).cachedZone called on nil"))
	}
	if l.cacheIdx < 0 || l.cacheIdx >= int32(int32(len(l.zone))) {
		return nil
	}
	return &l.zone[l.cacheIdx]
}

type zone struct {
	name   []byte
	offset int32
	isDST  bool
}

type zoneTrans struct {
	when  int64
	index uint8
	isstd bool
	isutc bool
}

var alpha int64 = -1 << 63

var omega int64 = 1<<63 - 1

var utcLoc Location

var utcLocDone bool

var localLoc Location

var localDone bool

func initUtcLoc() {
	if !utcLocDone {
		utcLocDone = true
		utcLoc.name = moxierun.Lit("UTC")
	}
}

func UTC() (rlocation *Location) {
	initUtcLoc()
	return &utcLoc
}

func Local() (rlocation *Location) { return &localLoc }

func locGet(l *Location) (rlocation *Location) {
	if l == nil {
		initUtcLoc()
		return &utcLoc
	}
	return l.get()
}

func (l *Location) get() (rlocation *Location) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Location).get called on nil"))
	}
	if l == nil {
		initUtcLoc()
		return &utcLoc
	}
	if l == &localLoc {
		initLocalOnce()
	}
	return l
}

func initLocalOnce() {
	if !localDone {
		localDone = true
		initLocal()
	}
}

func (l *Location) String() (rs string) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Location).String called on nil"))
	}
	return string(locGet(l).name)
}

var unnamedFixedZones []*Location

var unnamedFixedZonesDone bool

func FixedZone(name []byte, offset int32) (rlocation *Location) {

	var hoursBeforeUTC int32 = 12
	_ = hoursBeforeUTC
	var hoursAfterUTC int32 = 14
	_ = hoursAfterUTC
	hour := offset / 60 / 60
	_ = hour
	if int32(len(name)) == 0 && -hoursBeforeUTC <= hour && hour <= +hoursAfterUTC && hour*60*60 == offset {
		initUnnamedFixedZones(hoursBeforeUTC, hoursAfterUTC)
		return unnamedFixedZones[hour+hoursBeforeUTC]
	}
	return fixedZone(name, offset)
}

func initUnnamedFixedZones(hoursBeforeUTC int32, hoursAfterUTC int32) {
	if unnamedFixedZonesDone {
		return
	}
	unnamedFixedZonesDone = true
	unnamedFixedZones = make([]*Location, hoursBeforeUTC+1+hoursAfterUTC)
	for hr := -hoursBeforeUTC; hr <= hoursAfterUTC; hr++ {
		unnamedFixedZones[hr+hoursBeforeUTC] = fixedZone(moxierun.Lit(""), hr*60*60)
	}
}

func fixedZone(name []byte, offset int32) (rlocation *Location) {
	l := &Location{name: name, zone: []zone{{name, offset, false}}, tx: []zoneTrans{{alpha, 0, false, false}}, cacheStart: alpha, cacheEnd: omega}
	_ = l
	l.cacheIdx = 0
	return l
}

func (l *Location) lookup(sec int64) (name []byte, offset int32, start int64, end int64, isDST bool) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Location).lookup called on nil"))
	}
	l = locGet(l)
	if int32(len(l.zone)) == 0 {
		name = moxierun.Lit("UTC")
		offset = 0
		start = alpha
		end = omega
		isDST = false
		return name, offset, start, end, isDST
	}
	if cz := l.cachedZone(); cz != nil && l.cacheStart <= sec && sec < l.cacheEnd {
		name = cz.name
		offset = cz.offset
		start = l.cacheStart
		end = l.cacheEnd
		isDST = cz.isDST
		return name, offset, start, end, isDST
	}
	if int32(len(l.tx)) == 0 || sec < l.tx[0].when {
		fz := &l.zone[l.lookupFirstZone()]
		_ = fz
		name = fz.name
		offset = fz.offset
		start = alpha
		if int32(len(l.tx)) > 0 {
			end = l.tx[0].when
		} else {
			end = omega
		}
		isDST = fz.isDST
		return name, offset, start, end, isDST
	}

	tx := l.tx
	_ = tx
	end = omega
	var lo int32 = 0
	_ = lo
	var hi int32 = int32(len(tx))
	_ = hi
	for hi-lo > 1 {
		m := int32(uint32(lo+hi) >> 1)
		_ = m
		lim := tx[m].when
		_ = lim
		if sec < lim {
			end = lim
			hi = m
		} else {
			lo = m
		}
	}
	z := &l.zone[tx[lo].index]
	_ = z
	name = z.name
	offset = z.offset
	start = tx[lo].when

	isDST = z.isDST

	if lo == int32(len(tx))-1 && int32(len(l.extend)) != 0 {
		if ename, eoffset, estart, eend, eisDST, ok := tzset(l.extend, start, sec); ok {
			return []byte(ename), eoffset, estart, eend, eisDST
		}
	}
	return name, offset, start, end, isDST
}

func (l *Location) lookupFirstZone() (rn int32) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Location).lookupFirstZone called on nil"))
	}

	if !l.firstZoneUsed() {
		return 0
	}

	if int32(len(l.tx)) > 0 && l.zone[l.tx[0].index].isDST {
		for zi := int32(l.tx[0].index) - 1; zi >= 0; zi-- {
			if !l.zone[zi].isDST {
				return zi
			}
		}
	}

	for __moxie_i := range l.zone {
		_ = __moxie_i
		var zi int32 = int32(__moxie_i)
		_ = zi
		if !l.zone[zi].isDST {
			return zi
		}
	}

	return 0
}

func (l *Location) firstZoneUsed() (rok bool) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Location).firstZoneUsed called on nil"))
	}
	for _, tx := range l.tx {
		_ = tx
		if tx.index == 0 {
			return true
		}
	}
	return false
}

func tzset(s []byte, lastTxSec int64, sec int64) (name []byte, offset int32, start int64, end int64, isDST bool, ok bool) {
	var (
		stdName, dstName     []byte
		stdOffset, dstOffset int32
	)
	_ = stdName
	_ = dstName
	_ = stdOffset
	_ = dstOffset

	stdName, s, ok = tzsetName(s)
	if ok {
		stdOffset, s, ok = tzsetOffset(s)
	}
	if !ok {
		return moxierun.Lit(""), 0, 0, 0, false, false
	}

	stdOffset = -stdOffset
	if int32(len(s)) == 0 || s[0] == ',' {

		return []byte(stdName), stdOffset, lastTxSec, omega, false, true
	}
	dstName, s, ok = tzsetName(s)
	if ok {
		if int32(len(s)) == 0 || s[0] == ',' {
			dstOffset = stdOffset + secondsPerHour
		} else {
			dstOffset, s, ok = tzsetOffset(s)
			dstOffset = -dstOffset
		}
	}
	if !ok {
		return moxierun.Lit(""), 0, 0, 0, false, false
	}
	if int32(len(s)) == 0 {

		s = moxierun.Lit(",M3.2.0,M11.1.0")
	}

	if s[0] != ',' && s[0] != ';' {
		return moxierun.Lit(""), 0, 0, 0, false, false
	}
	s = moxierun.Reslice(s, int32(1), int32(len(s)))
	var startRule, endRule rule
	_ = startRule
	_ = endRule
	startRule, s, ok = tzsetRule(s)
	if !ok || int32(len(s)) == 0 || s[0] != ',' {
		return moxierun.Lit(""), 0, 0, 0, false, false
	}
	s = moxierun.Reslice(s, int32(1), int32(len(s)))
	endRule, s, ok = tzsetRule(s)
	if !ok || int32(len(s)) > 0 {
		return moxierun.Lit(""), 0, 0, 0, false, false
	}

	year, yday := func() (int32, int32) {
		__moxie_recv := func() absDays {
			__moxie_recv := absSeconds(sec + unixToInternal + internalToAbsolute)
			return __moxie_recv.days()
		}()
		_ = __moxie_recv
		return __moxie_recv.yearYday()
	}()
	_ = year
	_ = yday
	ysec := int64(yday-1)*secondsPerDay + sec%secondsPerDay
	_ = ysec
	ystart := sec - ysec
	_ = ystart
	startSec := int64(tzruleTime(year, startRule, stdOffset))
	_ = startSec
	endSec := int64(tzruleTime(year, endRule, dstOffset))
	_ = endSec
	dstIsDST, stdIsDST := true, false
	_ = dstIsDST
	_ = stdIsDST

	if endSec < startSec {
		startSec, endSec = endSec, startSec
		stdName, dstName = dstName, stdName
		stdOffset, dstOffset = dstOffset, stdOffset
		stdIsDST, dstIsDST = dstIsDST, stdIsDST
	}

	if ysec < startSec {
		return []byte(stdName), stdOffset, ystart, startSec + ystart, stdIsDST, true
	} else if ysec >= endSec {
		return []byte(stdName), stdOffset, endSec + ystart, ystart + 365*secondsPerDay, stdIsDST, true
	} else {
		return []byte(dstName), dstOffset, startSec + ystart, endSec + ystart, dstIsDST, true
	}
	panic("moxie: unreachable")
}

func tzsetName(s []byte) (rb []byte, rb2 []byte, rok bool) {
	if int32(len(s)) == 0 {
		return moxierun.Lit(""), moxierun.Lit(""), false
	}
	if s[0] != '<' {
		for __moxie_i, r := range s {
			_ = __moxie_i
			_ = r
			var i int32 = int32(__moxie_i)
			_ = i
			switch r {
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9', ',', '-', '+':
				if i < 3 {
					return moxierun.Lit(""), moxierun.Lit(""), false
				}
				return []byte(moxierun.Reslice(s, int32(0), int32(i))), []byte(moxierun.Reslice(s, int32(i), int32(len(s)))), true
			}
		}
		if int32(len(s)) < 3 {
			return moxierun.Lit(""), moxierun.Lit(""), false
		}
		return []byte(s), moxierun.Lit(""), true
	} else {
		for __moxie_i, r := range s {
			_ = __moxie_i
			_ = r
			var i int32 = int32(__moxie_i)
			_ = i
			if r == '>' {
				return []byte(moxierun.Reslice(s, int32(1), int32(i))), []byte(moxierun.Reslice(s, int32(i+1), int32(len(s)))), true
			}
		}
		return moxierun.Lit(""), moxierun.Lit(""), false
	}
	panic("moxie: unreachable")
}

func tzsetOffset(s []byte) (offset int32, rest []byte, ok bool) {
	if int32(len(s)) == 0 {
		return 0, moxierun.Lit(""), false
	}
	neg := false
	_ = neg
	if s[0] == '+' {
		s = moxierun.Reslice(s, int32(1), int32(len(s)))
	} else if s[0] == '-' {
		s = moxierun.Reslice(s, int32(1), int32(len(s)))
		neg = true
	}

	var hours int32
	_ = hours
	hours, s, ok = tzsetNum(s, 0, 24*7)
	if !ok {
		return 0, moxierun.Lit(""), false
	}
	off := hours * secondsPerHour
	_ = off
	if int32(len(s)) == 0 || s[0] != ':' {
		if neg {
			off = -off
		}
		return off, []byte(s), true
	}
	var mins int32
	_ = mins
	mins, s, ok = tzsetNum(moxierun.Reslice(s, int32(1), int32(len(s))), 0, 59)
	if !ok {
		return 0, moxierun.Lit(""), false
	}
	off += mins * secondsPerMinute
	if int32(len(s)) == 0 || s[0] != ':' {
		if neg {
			off = -off
		}
		return off, []byte(s), true
	}
	var secs int32
	_ = secs
	secs, s, ok = tzsetNum(moxierun.Reslice(s, int32(1), int32(len(s))), 0, 59)
	if !ok {
		return 0, moxierun.Lit(""), false
	}
	off += secs
	if neg {
		off = -off
	}
	return off, []byte(s), true
}

type ruleKind int32

const (
	ruleJulian       ruleKind = 0
	ruleDOY                   = ruleKind(1)
	ruleMonthWeekDay          = ruleKind(2)
)

type rule struct {
	kind ruleKind
	day  int32
	week int32
	mon  int32
	time int32
}

func tzsetRule(s []byte) (rrule rule, rb []byte, rok bool) {
	var r rule
	_ = r
	if int32(len(s)) == 0 {
		return rule{}, moxierun.Lit(""), false
	}
	ok := false
	_ = ok
	if s[0] == 'J' {
		var jday int32
		_ = jday
		jday, s, ok = tzsetNum(moxierun.Reslice(s, int32(1), int32(len(s))), 1, 365)
		if !ok {
			return rule{}, moxierun.Lit(""), false
		}
		r.kind = ruleJulian
		r.day = jday
	} else if s[0] == 'M' {
		var mon int32
		_ = mon
		mon, s, ok = tzsetNum(moxierun.Reslice(s, int32(1), int32(len(s))), 1, 12)
		if !ok || int32(len(s)) == 0 || s[0] != '.' {
			return rule{}, moxierun.Lit(""), false
		}
		var week int32
		_ = week
		week, s, ok = tzsetNum(moxierun.Reslice(s, int32(1), int32(len(s))), 1, 5)
		if !ok || int32(len(s)) == 0 || s[0] != '.' {
			return rule{}, moxierun.Lit(""), false
		}
		var day int32
		_ = day
		day, s, ok = tzsetNum(moxierun.Reslice(s, int32(1), int32(len(s))), 0, 6)
		if !ok {
			return rule{}, moxierun.Lit(""), false
		}
		r.kind = ruleMonthWeekDay
		r.day = day
		r.week = week
		r.mon = mon
	} else {
		var day int32
		_ = day
		day, s, ok = tzsetNum(s, 0, 365)
		if !ok {
			return rule{}, moxierun.Lit(""), false
		}
		r.kind = ruleDOY
		r.day = day
	}
	if int32(len(s)) == 0 || s[0] != '/' {
		r.time = 2 * secondsPerHour
		return r, []byte(s), true
	}
	offset, s, ok := tzsetOffset(moxierun.Reslice(s, int32(1), int32(len(s))))
	_ = offset
	_ = s
	_ = ok
	if !ok {
		return rule{}, moxierun.Lit(""), false
	}
	r.time = offset
	return r, []byte(s), true
}

func tzsetNum(s []byte, lo int32, hi int32) (num int32, rest []byte, ok bool) {
	if int32(len(s)) == 0 {
		return 0, moxierun.Lit(""), false
	}
	num = 0
	for __moxie_i, r := range s {
		_ = __moxie_i
		_ = r
		var i int32 = int32(__moxie_i)
		_ = i
		if r < '0' || r > '9' {
			if i == 0 || num < lo {
				return 0, moxierun.Lit(""), false
			}
			return num, []byte(moxierun.Reslice(s, int32(i), int32(len(s)))), true
		}
		num *= 10
		num += int32(r) - '0'
		if num > hi {
			return 0, moxierun.Lit(""), false
		}
	}
	if num < lo {
		return 0, moxierun.Lit(""), false
	}
	return num, moxierun.Lit(""), true
}

func tzruleTime(year int32, r rule, off int32) (rn int32) {
	var s int32
	_ = s
	switch r.kind {
	case ruleJulian:
		s = (r.day - 1) * int32(secondsPerDay)
		if isLeap(year) && r.day >= 60 {
			s += int32(secondsPerDay)
		}
	case ruleDOY:
		s = r.day * int32(secondsPerDay)
	case ruleMonthWeekDay:

		m1 := (r.mon+9)%12 + 1
		yy0 := year
		if r.mon <= 2 {
			yy0--
		}
		yy1 := yy0 / 100
		yy2 := yy0 % 100
		dow := ((26*m1-2)/10 + 1 + yy2 + yy2/4 + yy1/4 - 2*yy1) % 7
		if dow < 0 {
			dow += 7
		}

		d := r.day - dow
		if d < 0 {
			d += 7
		}
		for i := int32(1); i < r.week; i++ {
			if d+7 >= daysIn(Month(r.mon), year) {
				break
			}
			d += 7
		}
		d += daysBefore(Month(r.mon))
		if isLeap(year) && r.mon > 2 {
			d++
		}
		s = d * int32(secondsPerDay)
	}
	return s + r.time - off
}

func (l *Location) lookupName(name []byte, unix int64) (offset int32, ok bool) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Location).lookupName called on nil"))
	}
	l = locGet(l)

	for __moxie_i := range l.zone {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		z := &l.zone[i]
		_ = z
		if moxierun.BytesEqual(z.name, name) {
			nam, off, _, _, _ := l.lookup(unix - int64(z.offset))
			_ = nam
			_ = off
			if moxierun.BytesEqual(nam, z.name) {
				return off, true
			}
		}
	}

	for __moxie_i := range l.zone {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		z := &l.zone[i]
		_ = z
		if moxierun.BytesEqual(z.name, name) {
			return z.offset, true
		}
	}

	return offset, ok
}

var errLocation error

var zoneinfo *[]byte

var zoneinfoDone bool

func initZoneinfo() {
	if zoneinfoDone {
		return
	}
	zoneinfoDone = true

	envStr, _ := syscall.Getenv(moxierun.Lit("ZONEINFO"))
	_ = envStr
	env := []byte(envStr)
	_ = env
	zoneinfo = &env
}

func LoadLocation(name []byte) (rlocation *Location, rerr error) {
	if int32(len(name)) == 0 || moxierun.BytesEqual(name, moxierun.Lit("UTC")) {
		return UTC(), nil
	}
	if moxierun.BytesEqual(name, moxierun.Lit("Local")) {
		return Local(), nil
	}
	if containsDotDot(name) || name[0] == '/' || name[0] == '\\' {

		return nil, errLocation
	}
	initZoneinfo()
	var firstErr error
	_ = firstErr
	if int32(len(*zoneinfo)) != 0 {
		if zoneData, err := loadTzinfoFromDirOrZip(*zoneinfo, name); err == nil {
			z, lerr := LoadLocationFromTZData(name, zoneData)
			_ = z
			_ = lerr
			if lerr == nil {
				return z, nil
			}
			firstErr = lerr
		} else if err != syscall.ENOENT {
			firstErr = err
		}
	}
	if z, err := loadLocation(name, _platformZoneSources()); err == nil {
		return z, nil
	} else if firstErr == nil {
		firstErr = err
	}
	return nil, firstErr
}

func containsDotDot(s []byte) (rok bool) {
	if int32(len(s)) < 2 {
		return false
	}
	for i := int32(0); i < int32(len(s))-1; i++ {
		if s[i] == '.' && s[i+1] == '.' {
			return true
		}
	}
	return false
}

func (v zone) String() string {
	return string(moxierun.Render(v))
}

func (v zoneTrans) String() string {
	return string(moxierun.Render(v))
}

func (v rule) String() string {
	return string(moxierun.Render(v))
}
