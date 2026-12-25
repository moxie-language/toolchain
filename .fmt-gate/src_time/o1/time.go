package time

import (
	"moxieout/errors"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type Time struct {
	wall uint64
	ext  int64
	loc  *Location
}

var hasMonotonic uint64 = 1 << 63

var maxWall = wallToInternal + (1<<33 - 1)

var minWall = wallToInternal

var nsecMask uint64 = 1<<30 - 1

var nsecShift int32 = 30

func (t *Time) nsec() (rn int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).nsec called on nil"))
	}
	return int32(t.wall & nsecMask)
}

func (t *Time) sec() (rn int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).sec called on nil"))
	}
	if t.wall&hasMonotonic != 0 {
		return wallToInternal + int64(t.wall<<1>>(nsecShift+1))
	}
	return t.ext
}

func (t *Time) unixSec() (rn int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).unixSec called on nil"))
	}
	return t.sec() + internalToUnix
}

func (t *Time) addSec(d int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).addSec called on nil"))
	}
	if t.wall&hasMonotonic != 0 {
		sec := int64(t.wall << 1 >> (nsecShift + 1))
		_ = sec
		dsec := sec + d
		_ = dsec
		if 0 <= dsec && dsec <= 1<<33-1 {
			t.wall = t.wall&nsecMask | uint64(dsec)<<nsecShift | hasMonotonic
			return
		}

		t.stripMono()
	}

	sum := t.ext + d
	_ = sum
	if (sum > t.ext) == (d > 0) {
		t.ext = sum
	} else if d > 0 {
		t.ext = 1<<63 - 1
	} else {
		t.ext = -(1<<63 - 1)
	}
}

func (t *Time) setLoc(loc *Location) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).setLoc called on nil"))
	}
	if loc == &utcLoc {
		loc = nil
	}
	t.stripMono()
	t.loc = loc
}

func (t *Time) stripMono() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).stripMono called on nil"))
	}
	if t.wall&hasMonotonic != 0 {
		t.ext = t.sec()
		t.wall &= nsecMask
	}
}

func (t *Time) setMono(m int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).setMono called on nil"))
	}
	if t.wall&hasMonotonic == 0 {
		sec := t.ext
		_ = sec
		if sec < minWall || maxWall < sec {
			return
		}
		t.wall |= hasMonotonic | uint64(sec-minWall)<<nsecShift
	}
	t.ext = m
}

func (t *Time) mono() (rn int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).mono called on nil"))
	}
	if t.wall&hasMonotonic == 0 {
		return 0
	}
	return t.ext
}

func (t *Time) IsZero() (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).IsZero called on nil"))
	}
	return t.sec() == 0 && t.nsec() == 0
}

func (t *Time) After(u Time) (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).After called on nil"))
	}
	if t.wall&u.wall&hasMonotonic != 0 {
		return t.ext > u.ext
	}
	ts := t.sec()
	_ = ts
	us := u.sec()
	_ = us
	return ts > us || ts == us && t.nsec() > u.nsec()
}

func (t *Time) Before(u Time) (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Before called on nil"))
	}
	if t.wall&u.wall&hasMonotonic != 0 {
		return t.ext < u.ext
	}
	ts := t.sec()
	_ = ts
	us := u.sec()
	_ = us
	return ts < us || ts == us && t.nsec() < u.nsec()
}

func (t *Time) Compare(u Time) (rn int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Compare called on nil"))
	}
	var tc, uc int64
	_ = tc
	_ = uc
	if t.wall&u.wall&hasMonotonic != 0 {
		tc, uc = t.ext, u.ext
	} else {
		tc, uc = t.sec(), u.sec()
		if tc == uc {
			tc, uc = int64(t.nsec()), int64(u.nsec())
		}
	}
	switch {
	case tc < uc:
		return -1
	case tc > uc:
		return +1
	}
	return 0
}

func (t Time) Equal(u Time) (rok bool) {
	if t.wall&u.wall&hasMonotonic != 0 {
		return t.ext == u.ext
	}
	return t.sec() == u.sec() && t.nsec() == u.nsec()
}

type Month int32

const (
	January   Month = 1 + 0
	February        = Month(1 + 1)
	March           = Month(1 + 2)
	April           = Month(1 + 3)
	May             = Month(1 + 4)
	June            = Month(1 + 5)
	July            = Month(1 + 6)
	August          = Month(1 + 7)
	September       = Month(1 + 8)
	October         = Month(1 + 9)
	November        = Month(1 + 10)
	December        = Month(1 + 11)
)

func (m Month) String() (rs string) {
	if January <= m && m <= December {
		lmn := _longMonthNames()
		_ = lmn
		return string(lmn[m-1])
	}
	buf := make([]byte, 20)
	_ = buf
	n := fmtInt(buf, int32(len(buf)), uint64(m))
	_ = n
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("%!Month("), []byte(moxierun.Reslice(buf, int32(n), int32(len(buf)))), moxierun.Lit(")")}))
}

type Weekday int32

const (
	Sunday    Weekday = 0
	Monday            = Weekday(1)
	Tuesday           = Weekday(2)
	Wednesday         = Weekday(3)
	Thursday          = Weekday(4)
	Friday            = Weekday(5)
	Saturday          = Weekday(6)
)

func (d Weekday) String() (rs string) {
	if Sunday <= d && d <= Saturday {
		ldn := _longDayNames()
		_ = ldn
		return string(ldn[d])
	}
	buf := make([]byte, 20)
	_ = buf
	n := fmtInt(buf, int32(len(buf)), uint64(d))
	_ = n
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("%!Weekday("), []byte(moxierun.Reslice(buf, int32(n), int32(len(buf)))), moxierun.Lit(")")}))
}

var secondsPerMinute int32 = 60

var secondsPerHour int32 = 60 * secondsPerMinute

var secondsPerDay int64 = 24 * int64(secondsPerHour)

var secondsPerWeek = 7 * secondsPerDay

var daysPer400Years int32 = 365*400 + 97

var marchThruDecember absYday = 31 + 30 + 31 + 30 + 31 + 31 + 30 + 31 + 30 + 31

var absoluteYears uint64 = 292277022400

var internalYear int32 = 1

var absoluteToInternal int64 = -(int64(absoluteYears)*146097/400 + int64(marchThruDecember)) * secondsPerDay

var internalToAbsolute = -absoluteToInternal

var unixToInternal int64 = (1969*365 + 1969/4 - 1969/100 + 1969/400) * secondsPerDay

var internalToUnix int64 = -unixToInternal

var absoluteToUnix = absoluteToInternal + internalToUnix

var unixToAbsolute = unixToInternal + internalToAbsolute

var wallToInternal int64 = (1884*365 + 1884/4 - 1884/100 + 1884/400) * secondsPerDay

type absSeconds uint64

type absDays uint64

type absCentury uint64

type absCyear int32

type absYday int32

type absMonth int32

type absLeap int32

type absJanFeb int32

func dateToAbsDays(year int64, month Month, day int32) (rabsDays absDays) {

	amonth := uint32(month)
	_ = amonth
	janFeb := uint32(0)
	_ = janFeb
	if amonth < 3 {
		janFeb = 1
	}
	amonth += 12 * janFeb
	y := uint64(year) - uint64(janFeb) + absoluteYears
	_ = y

	ayday := (979*amonth - 2919) >> 5
	_ = ayday
	century := y / 100
	_ = century
	cyear := uint32(y % 100)
	_ = cyear
	cday := 1461 * cyear / 4
	_ = cday
	centurydays := 146097 * century / 4
	_ = centurydays
	return absDays(centurydays + uint64(int64(cday+ayday)+int64(day)-1))
}

func (abs absSeconds) days() (rabsDays absDays) {
	return absDays(abs / absSeconds(secondsPerDay))
}

func (days absDays) split() (century absCentury, cyear absCyear, ayday absYday) {

	d := 4*uint64(days) + 3
	_ = d
	century = absCentury(d / 146097)

	cd := uint32(d%146097) | 3
	_ = cd

	hi, lo := bits.Mul32(2939745, uint32(cd))
	_ = hi
	_ = lo
	cyear = absCyear(hi)
	ayday = absYday(lo / 2939745 / 4)
	return century, cyear, ayday
}

func (ayday absYday) split() (m absMonth, mday int32) {

	d := 2141*uint32(ayday) + 197913
	_ = d
	return absMonth(d >> 16), 1 + int32((d&0xFFFF)/2141)
}

func (ayday absYday) janFeb() (rabsJanFeb absJanFeb) {

	jf := absJanFeb(0)
	_ = jf
	if ayday >= marchThruDecember {
		jf = 1
	}
	return jf
}

func (m absMonth) month(janFeb absJanFeb) (rmonth Month) {

	return Month(m) - Month(janFeb)*12
}

func (century absCentury) leap(cyear absCyear) (rabsLeap absLeap) {
	var y4ok int32 = 0
	_ = y4ok
	if cyear%4 == 0 {
		y4ok = 1
	}
	var y100ok int32 = 0
	_ = y100ok
	if cyear != 0 {
		y100ok = 1
	}
	var y400ok int32 = 0
	_ = y400ok
	if century%4 == 0 {
		y400ok = 1
	}
	return absLeap(y4ok & (y100ok | y400ok))
}

func (century absCentury) year(cyear absCyear, janFeb absJanFeb) (rn int32) {

	return int32(uint64(century)*100-absoluteYears) + int32(cyear) + int32(janFeb)
}

func (ayday absYday) yday(janFeb absJanFeb, leap absLeap) (rn int32) {

	return int32(ayday) + (1 + 31 + 28) + int32(leap)&^int32(janFeb) - 365*int32(janFeb)
}

func (days absDays) date() (year int32, month Month, day int32) {
	century, cyear, ayday := days.split()
	_ = century
	_ = cyear
	_ = ayday
	amonth, day := ayday.split()
	_ = amonth
	_ = day
	janFeb := ayday.janFeb()
	_ = janFeb
	year = century.year(cyear, janFeb)
	month = amonth.month(janFeb)
	return year, month, day
}

func (days absDays) yearYday() (year int32, yday int32) {
	century, cyear, ayday := days.split()
	_ = century
	_ = cyear
	_ = ayday
	janFeb := ayday.janFeb()
	_ = janFeb
	year = century.year(cyear, janFeb)
	yday = ayday.yday(janFeb, century.leap(cyear))
	return year, yday
}

func (t *Time) absSec() (rabsSeconds absSeconds) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).absSec called on nil"))
	}
	l := t.loc
	_ = l

	if l == nil || l == &localLoc {
		l = locGet(l)
	}
	sec := t.unixSec()
	_ = sec
	if l != &utcLoc {
		if cz := l.cachedZone(); cz != nil && l.cacheStart <= sec && sec < l.cacheEnd {
			sec += int64(cz.offset)
		} else {
			_, offset, _, _, _ := l.lookup(sec)
			_ = offset
			sec += int64(offset)
		}
	}
	return absSeconds(sec + (unixToInternal + internalToAbsolute))
}

func (t *Time) locabs() (name []byte, offset int32, abs absSeconds) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).locabs called on nil"))
	}
	l := t.loc
	_ = l
	if l == nil || l == &localLoc {
		l = locGet(l)
	}

	sec := t.unixSec()
	_ = sec
	if l != &utcLoc {
		if cz := l.cachedZone(); cz != nil && l.cacheStart <= sec && sec < l.cacheEnd {
			name = cz.name
			offset = cz.offset
		} else {
			name, offset, _, _, _ = l.lookup(sec)
		}
		sec += int64(offset)
	} else {
		name = moxierun.Lit("UTC")
	}
	abs = absSeconds(sec + (unixToInternal + internalToAbsolute))
	return name, offset, abs
}

func (t *Time) Date() (year int32, month Month, day int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Date called on nil"))
	}
	return func() (int32, Month, int32) {
		__moxie_recv := func() absDays {
			__moxie_recv := t.absSec()
			return __moxie_recv.days()
		}()
		_ = __moxie_recv
		return __moxie_recv.date()
	}()
}

func (t *Time) Year() (rn int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Year called on nil"))
	}
	century, cyear, ayday := func() (absCentury, absCyear, absYday) {
		__moxie_recv := func() absDays {
			__moxie_recv := t.absSec()
			return __moxie_recv.days()
		}()
		_ = __moxie_recv
		return __moxie_recv.split()
	}()
	_ = century
	_ = cyear
	_ = ayday
	janFeb := ayday.janFeb()
	_ = janFeb
	return century.year(cyear, janFeb)
}

func (t *Time) Month() (rmonth Month) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Month called on nil"))
	}
	_, _, ayday := func() (absCentury, absCyear, absYday) {
		__moxie_recv := func() absDays {
			__moxie_recv := t.absSec()
			return __moxie_recv.days()
		}()
		_ = __moxie_recv
		return __moxie_recv.split()
	}()
	_ = ayday
	amonth, _ := ayday.split()
	_ = amonth
	return amonth.month(ayday.janFeb())
}

func (t *Time) Day() (rn int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Day called on nil"))
	}
	_, _, ayday := func() (absCentury, absCyear, absYday) {
		__moxie_recv := func() absDays {
			__moxie_recv := t.absSec()
			return __moxie_recv.days()
		}()
		_ = __moxie_recv
		return __moxie_recv.split()
	}()
	_ = ayday
	_, day := ayday.split()
	_ = day
	return day
}

func (t *Time) Weekday() (rweekday Weekday) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Weekday called on nil"))
	}
	return func() Weekday {
		__moxie_recv := func() absDays {
			__moxie_recv := t.absSec()
			return __moxie_recv.days()
		}()
		_ = __moxie_recv
		return __moxie_recv.weekday()
	}()
}

func (days absDays) weekday() (rweekday Weekday) {

	return Weekday((uint64(days) + uint64(Wednesday)) % 7)
}

func (t *Time) ISOWeek() (year int32, week int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).ISOWeek called on nil"))
	}

	days := func() absDays {
		__moxie_recv := t.absSec()
		_ = __moxie_recv
		return __moxie_recv.days()
	}()
	_ = days
	thu := days + absDays(Thursday-(func() Weekday {
		__moxie_recv := (days - 1)
		_ = __moxie_recv
		return __moxie_recv.weekday()
	}()+1))
	_ = thu
	year, yday := thu.yearYday()
	_ = year
	_ = yday
	return year, (yday-1)/7 + 1
}

func (t *Time) Clock() (hour int32, minute int32, sec int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Clock called on nil"))
	}
	return func() (int32, int32, int32) {
		__moxie_recv := t.absSec()
		_ = __moxie_recv
		return __moxie_recv.clock()
	}()
}

func (abs absSeconds) clock() (hour int32, minute int32, sec int32) {
	sec = int32(abs % absSeconds(secondsPerDay))
	hour = sec / secondsPerHour
	sec -= hour * secondsPerHour
	minute = sec / secondsPerMinute
	sec -= minute * secondsPerMinute
	return hour, minute, sec
}

func (t *Time) Hour() (rn int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Hour called on nil"))
	}
	return int32(t.absSec()%absSeconds(secondsPerDay)) / secondsPerHour
}

func (t *Time) Minute() (rn int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Minute called on nil"))
	}
	return int32(t.absSec()%absSeconds(secondsPerHour)) / secondsPerMinute
}

func (t *Time) Second() (rn int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Second called on nil"))
	}
	return int32(t.absSec() % absSeconds(secondsPerMinute))
}

func (t *Time) Nanosecond() (rn int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Nanosecond called on nil"))
	}
	return int32(t.nsec())
}

func (t *Time) YearDay() (rn int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).YearDay called on nil"))
	}
	_, yday := func() (int32, int32) {
		__moxie_recv := func() absDays {
			__moxie_recv := t.absSec()
			return __moxie_recv.days()
		}()
		_ = __moxie_recv
		return __moxie_recv.yearYday()
	}()
	_ = yday
	return yday
}

type Duration int64

var minDuration Duration = -1 << 63

var maxDuration Duration = 1<<63 - 1

var Nanosecond Duration = 1

var Microsecond = 1000 * Nanosecond

var Millisecond = 1000 * Microsecond

var Second = 1000 * Millisecond

var Minute = 60 * Second

var Hour = 60 * Minute

func (d Duration) String() (rs string) {
	buf := make([]byte, 32)
	_ = buf
	n := d.format(buf)
	_ = n
	return string(moxierun.Reslice(buf, int32(n), int32(len(buf))))
}

func (d Duration) format(buf []byte) (rn int32) {
	var w int32 = int32(len(buf))
	_ = w
	u := uint64(d)
	_ = u
	neg := d < 0
	_ = neg
	if neg {
		u = -u
	}
	if u < uint64(Second) {

		var prec int32
		_ = prec
		w--
		buf[w] = 's'
		w--
		switch {
		case u == 0:
			buf[w] = '0'
			return w
		case u < uint64(Microsecond):

			prec = 0
			buf[w] = 'n'
		case u < uint64(Millisecond):

			prec = 3

			w--
			buf[w] = 0xC2
			buf[w+1] = 0xB5
		default:

			prec = 6
			buf[w] = 'm'
		}
		w, u = fmtFrac(buf, w, u, prec)
		w = fmtInt(buf, w, u)
	} else {
		w--
		buf[w] = 's'
		w, u = fmtFrac(buf, w, u, 9)

		w = fmtInt(buf, w, u%60)
		u /= 60

		if u > 0 {
			w--
			buf[w] = 'm'
			w = fmtInt(buf, w, u%60)
			u /= 60

			if u > 0 {
				w--
				buf[w] = 'h'
				w = fmtInt(buf, w, u)
			}
		}
	}
	if neg {
		w--
		buf[w] = '-'
	}
	return w
}

func fmtFrac(buf []byte, w int32, v uint64, prec int32) (nw int32, nv uint64) {

	pr := false
	_ = pr
	for i := int32(0); i < prec; i++ {
		digit := v % 10
		_ = digit
		pr = pr || digit != 0
		if pr {
			w--
			buf[w] = byte(digit) + '0'
		}
		v /= 10
	}
	if pr {
		w--
		buf[w] = '.'
	}
	return w, v
}

func fmtInt(buf []byte, w int32, v uint64) (rn int32) {
	if v == 0 {
		w--
		buf[w] = '0'
	} else {
		for v > 0 {
			w--
			buf[w] = byte(v%10) + '0'
			v /= 10
		}
	}
	return w
}

func (d Duration) Nanoseconds() (rn int64) { return int64(d) }

func (d Duration) Microseconds() (rn int64) { return int64(d) / 1e3 }

func (d Duration) Milliseconds() (rn int64) { return int64(d) / 1e6 }

func (d Duration) Seconds() (rfloat64 float64) {
	sec := d / Second
	_ = sec
	nsec := d % Second
	_ = nsec
	return float64(sec) + float64(nsec)/1e9
}

func (d Duration) Minutes() (rfloat64 float64) {
	mins := d / Minute
	_ = mins
	nsec := d % Minute
	_ = nsec
	return float64(mins) + float64(nsec)/(60*1e9)
}

func (d Duration) Hours() (rfloat64 float64) {
	hour := d / Hour
	_ = hour
	nsec := d % Hour
	_ = nsec
	return float64(hour) + float64(nsec)/(60*60*1e9)
}

func (d Duration) Truncate(m Duration) (rduration Duration) {
	if m <= 0 {
		return d
	}
	return d - d%m
}

func lessThanHalf(x Duration, y Duration) (rok bool) {
	return uint64(x)+uint64(x) < uint64(y)
}

func (d Duration) Round(m Duration) (rduration Duration) {
	if m <= 0 {
		return d
	}
	r := d % m
	_ = r
	if d < 0 {
		r = -r
		if lessThanHalf(r, m) {
			return d + r
		}
		if d1 := d - m + r; d1 < d {
			return d1
		}
		return minDuration
	}
	if lessThanHalf(r, m) {
		return d - r
	}
	if d1 := d + m - r; d1 > d {
		return d1
	}
	return maxDuration
}

func (d Duration) Abs() (rduration Duration) {
	switch {
	case d >= 0:
		return d
	case d == minDuration:
		return maxDuration
	default:
		return -d
	}
	panic("moxie: unreachable")
}

func (t *Time) Add(d Duration) (rtime Time) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Add called on nil"))
	}
	nt := *t
	_ = nt
	dsec := int64(d / 1e9)
	_ = dsec
	nsec := nt.nsec() + int32(d%1e9)
	_ = nsec
	if nsec >= 1e9 {
		dsec++
		nsec -= 1e9
	} else if nsec < 0 {
		dsec--
		nsec += 1e9
	}
	nt.wall = nt.wall&^nsecMask | uint64(nsec)
	nt.addSec(dsec)
	if nt.wall&hasMonotonic != 0 {
		te := nt.ext + int64(d)
		_ = te
		if d < 0 && te > nt.ext || d > 0 && te < nt.ext {

			nt.stripMono()
		} else {
			nt.ext = te
		}
	}
	return nt
}

func (t *Time) Sub(u Time) (rduration Duration) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Sub called on nil"))
	}
	if t.wall&u.wall&hasMonotonic != 0 {
		return subMono(t.ext, u.ext)
	}
	d := Duration(t.sec()-u.sec())*Second + Duration(t.nsec()-u.nsec())
	_ = d

	switch {
	case func() bool {
		__moxie_recv := u.Add(d)
		_ = __moxie_recv
		return __moxie_recv.Equal(*t)
	}():
		return d
	case t.Before(u):
		return minDuration
	default:
		return maxDuration
	}
	panic("moxie: unreachable")
}

func subMono(t int64, u int64) (rduration Duration) {
	d := Duration(t - u)
	_ = d
	if d < 0 && t > u {
		return maxDuration
	}
	if d > 0 && t < u {
		return minDuration
	}
	return d
}

func Since(t Time) (rduration Duration) {
	if t.wall&hasMonotonic != 0 && !runtimeIsBubbled() {

		return subMono(runtimeNano()-initStartNano(), t.ext)
	}
	return func() Duration {
		__moxie_recv := Now()
		_ = __moxie_recv
		return __moxie_recv.Sub(t)
	}()
}

func Until(t Time) (rduration Duration) {
	if t.wall&hasMonotonic != 0 && !runtimeIsBubbled() {

		return subMono(t.ext, runtimeNano()-initStartNano())
	}
	return t.Sub(Now())
}

func (t *Time) AddDate(years int32, months int32, days int32) (rtime Time) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).AddDate called on nil"))
	}
	year, month, day := t.Date()
	_ = year
	_ = month
	_ = day
	hour, minute, sec := t.Clock()
	_ = hour
	_ = minute
	_ = sec
	return Date(year+years, month+Month(months), day+days, hour, minute, sec, int32(t.nsec()), t.Location())
}

func daysBefore(m Month) (rn int32) {
	var adj int32 = 0
	_ = adj
	if m >= March {
		adj = -2
	}

	return (214*int32(m)-211)/7 + adj
}

func daysIn(m Month, year int32) (rn int32) {
	if m == February {
		if isLeap(year) {
			return 29
		}
		return 28
	}

	return 30 + int32((m+m>>3)&1)
}

func now() (sec int64, nsec int32, mono int64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname now is not implemented"))
	panic("moxie: unreachable")
}

func runtimeNow() (sec int64, nsec int32, mono int64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtimeNow is not implemented"))
	panic("moxie: unreachable")
}

func runtimeNano() (rn int64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtimeNano is not implemented"))
	panic("moxie: unreachable")
}

func runtimeIsBubbled() (rok bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtimeIsBubbled is not implemented"))
	panic("moxie: unreachable")
}

var _startNanoDone bool

var _startNanoVal int64

func initStartNano() (rn int64) {
	if !_startNanoDone {
		_startNanoDone = true
		_startNanoVal = runtimeNano() - 1
	}
	return _startNanoVal
}

func Now() (rtime Time) {
	sec, nsec, mono := runtimeNow()
	_ = sec
	_ = nsec
	_ = mono
	if mono == 0 {
		return Time{uint64(nsec), sec + unixToInternal, Local()}
	}
	mono -= initStartNano()
	sec += unixToInternal - minWall
	if uint64(sec)>>33 != 0 {
		return Time{uint64(nsec), sec + minWall, Local()}
	}
	return Time{hasMonotonic | uint64(sec)<<nsecShift | uint64(nsec), mono, Local()}
}

func unixTime(sec int64, nsec int32) (rtime Time) {
	return Time{uint64(nsec), sec + unixToInternal, Local()}
}

func (t *Time) UTC() (rtime Time) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).UTC called on nil"))
	}
	nt := *t
	_ = nt
	nt.setLoc(&utcLoc)
	return nt
}

func (t *Time) Local() (rtime Time) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Local called on nil"))
	}
	nt := *t
	_ = nt
	nt.setLoc(Local())
	return nt
}

func (t *Time) In(loc *Location) (rtime Time) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).In called on nil"))
	}
	if loc == nil {
		moxierun.Fatal(moxierun.Lit("time: missing Location in call to Time.In"))
	}
	nt := *t
	_ = nt
	nt.setLoc(loc)
	return nt
}

func (t *Time) Location() (rlocation *Location) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Location called on nil"))
	}
	l := t.loc
	_ = l
	if l == nil {
		l = UTC()
	}
	return l
}

func (t *Time) Zone() (name []byte, offset int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Zone called on nil"))
	}
	name, offset, _, _, _ = t.loc.lookup(t.unixSec())
	return name, offset
}

func (t *Time) ZoneBounds() (start Time, end Time) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).ZoneBounds called on nil"))
	}
	_, _, startSec, endSec, _ := t.loc.lookup(t.unixSec())
	_ = startSec
	_ = endSec
	if startSec != alpha {
		start = unixTime(startSec, 0)
		start.setLoc(t.loc)
	}
	if endSec != omega {
		end = unixTime(endSec, 0)
		end.setLoc(t.loc)
	}
	return start, end
}

func (t *Time) Unix() (rn int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Unix called on nil"))
	}
	return t.unixSec()
}

func (t *Time) UnixMilli() (rn int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).UnixMilli called on nil"))
	}
	return t.unixSec()*1e3 + int64(t.nsec())/1e6
}

func (t *Time) UnixMicro() (rn int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).UnixMicro called on nil"))
	}
	return t.unixSec()*1e6 + int64(t.nsec())/1e3
}

func (t *Time) UnixNano() (rn int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).UnixNano called on nil"))
	}
	return (t.unixSec())*1e9 + int64(t.nsec())
}

const (
	timeBinaryVersionV1 byte = 0 + 1
	timeBinaryVersionV2      = byte(1 + 1)
)

func (t *Time) AppendBinary(b []byte) (rb []byte, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).AppendBinary called on nil"))
	}
	var offsetMin int16
	_ = offsetMin
	var offsetSec int8
	_ = offsetSec
	version := timeBinaryVersionV1
	_ = version
	if t.Location() == UTC() {
		offsetMin = -1
	} else {
		_, offset := t.Zone()
		_ = offset
		if offset%60 != 0 {
			version = timeBinaryVersionV2
			offsetSec = int8(offset % 60)
		}
		offset /= 60
		if offset < -32768 || offset == -1 || offset > 32767 {
			return []byte(b), errors.New(moxierun.Lit("Time.MarshalBinary: unexpected zone offset"))
		}
		offsetMin = int16(offset)
	}
	sec := t.sec()
	_ = sec
	nsec := t.nsec()
	_ = nsec
	b = moxierun.Push(b, version, byte(sec>>56), byte(sec>>48), byte(sec>>40), byte(sec>>32), byte(sec>>24), byte(sec>>16), byte(sec>>8), byte(sec), byte(nsec>>24), byte(nsec>>16), byte(nsec>>8), byte(nsec), byte(offsetMin>>8), byte(offsetMin))

	if version == timeBinaryVersionV2 {
		b = moxierun.Push(b, byte(offsetSec))
	}
	return []byte(b), nil
}

func (t *Time) MarshalBinary() (rb []byte, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).MarshalBinary called on nil"))
	}
	b, err := t.AppendBinary(make([]byte, 0, 16))
	_ = b
	_ = err
	if err != nil {
		return nil, err
	}
	return []byte(b), nil
}

func (t *Time) UnmarshalBinary(data []byte) (rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).UnmarshalBinary called on nil"))
	}
	buf := data
	_ = buf
	if int32(len(buf)) == 0 {
		return errors.New(moxierun.Lit("Time.UnmarshalBinary: no data"))
	}
	version := buf[0]
	_ = version
	if version != timeBinaryVersionV1 && version != timeBinaryVersionV2 {
		return errors.New(moxierun.Lit("Time.UnmarshalBinary: unsupported version"))
	}
	var wantLen int32 = 1 + 8 + 4 + 2
	_ = wantLen

	if version == timeBinaryVersionV2 {
		wantLen++
	}
	if int32(len(buf)) != wantLen {
		return errors.New(moxierun.Lit("Time.UnmarshalBinary: invalid length"))
	}
	buf = moxierun.Reslice(buf, int32(1), int32(len(buf)))
	sec := int64(buf[7]) | int64(buf[6])<<8 | int64(buf[5])<<16 | int64(buf[4])<<24 | int64(buf[3])<<32 | int64(buf[2])<<40 | int64(buf[1])<<48 | int64(buf[0])<<56
	_ = sec
	buf = moxierun.Reslice(buf, int32(8), int32(len(buf)))
	nsec := int32(buf[3]) | int32(buf[2])<<8 | int32(buf[1])<<16 | int32(buf[0])<<24
	_ = nsec
	buf = moxierun.Reslice(buf, int32(4), int32(len(buf)))
	offset := int32(int16(buf[1])|int16(buf[0])<<8) * 60
	_ = offset
	if version == timeBinaryVersionV2 {
		offset += int32(buf[2])
	}
	*t = Time{}
	t.wall = uint64(nsec)
	t.ext = sec
	if offset == -1*60 {
		t.setLoc(&utcLoc)
	} else if _, localoff, _, _, _ := func() ([]byte, int32, int64, int64, bool) {
		__moxie_recv := Local()
		_ = __moxie_recv
		return __moxie_recv.lookup(t.unixSec())
	}(); offset == localoff {
		t.setLoc(Local())
	} else {
		t.setLoc(FixedZone(moxierun.Lit(""), offset))
	}
	return nil
}

func (t *Time) GobEncode() (rb []byte, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).GobEncode called on nil"))
	}
	return t.MarshalBinary()
}

func (t *Time) GobDecode(data []byte) (rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).GobDecode called on nil"))
	}
	return t.UnmarshalBinary(data)
}

func (t *Time) MarshalJSON() (rb []byte, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).MarshalJSON called on nil"))
	}
	b := make([]byte, 0, int32(len(RFC3339Nano))+int32(len(moxierun.Lit(`""`))))
	_ = b
	b = moxierun.Push(b, '"')
	b, err := t.appendStrictRFC3339(b)
	_ = b
	_ = err
	b = moxierun.Push(b, '"')
	if err != nil {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("Time.MarshalJSON: "), []byte(err.Error())))
	}
	return []byte(b), nil
}

func (t *Time) UnmarshalJSON(data []byte) (rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).UnmarshalJSON called on nil"))
	}
	if moxierun.BytesEqual([]byte(data), moxierun.Lit("null")) {
		return nil
	}

	if int32(len(data)) < 2 || data[0] != '"' || data[int32(len(data))-1] != '"' {
		return errors.New(moxierun.Lit("Time.UnmarshalJSON: input is not a JSON string"))
	}
	data = moxierun.Reslice(data, int32(int32(len(moxierun.Lit(`"`)))), int32(int32(len(data))-int32(len(moxierun.Lit(`"`)))))
	var err error
	_ = err
	*t, err = parseStrictRFC3339(data)
	return err
}

func (t *Time) appendTo(b []byte, errPrefix []byte) (rb []byte, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).appendTo called on nil"))
	}
	b, err := t.appendStrictRFC3339(b)
	_ = b
	_ = err
	if err != nil {
		return nil, errors.New(moxierun.Concat([]byte(errPrefix), []byte(err.Error())))
	}
	return []byte(b), nil
}

func (t *Time) AppendText(b []byte) (rb []byte, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).AppendText called on nil"))
	}
	return t.appendTo(b, moxierun.Lit("Time.AppendText: "))
}

func (t *Time) MarshalText() (rb []byte, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).MarshalText called on nil"))
	}
	return t.appendTo(make([]byte, 0, int32(len(RFC3339Nano))), moxierun.Lit("Time.MarshalText: "))
}

func (t *Time) UnmarshalText(data []byte) (rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).UnmarshalText called on nil"))
	}
	var err error
	_ = err
	*t, err = parseStrictRFC3339(data)
	return err
}

func Unix(sec int64, nsec int64) (rtime Time) {
	if nsec < 0 || nsec >= 1e9 {
		n := nsec / 1e9
		_ = n
		sec += n
		nsec -= n * 1e9
		if nsec < 0 {
			nsec += 1e9
			sec--
		}
	}
	return unixTime(sec, int32(nsec))
}

func UnixMilli(msec int64) (rtime Time) {
	return Unix(msec/1e3, (msec%1e3)*1e6)
}

func UnixMicro(usec int64) (rtime Time) {
	return Unix(usec/1e6, (usec%1e6)*1e3)
}

func (t *Time) IsDST() (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).IsDST called on nil"))
	}
	_, _, _, _, isDST := t.loc.lookup(t.Unix())
	_ = isDST
	return isDST
}

func isLeap(year int32) (rok bool) {
	var mask int32 = 0xf
	_ = mask
	if year%25 != 0 {
		mask = 3
	}
	return year&mask == 0
}

func norm(hi int32, lo int32, base int32) (nhi int32, nlo int32) {
	if lo < 0 {
		n := (-lo-1)/base + 1
		_ = n
		hi -= n
		lo += n * base
	}
	if lo >= base {
		n := lo / base
		_ = n
		hi += n
		lo -= n * base
	}
	return hi, lo
}

func Date(year int32, month Month, day int32, hour int32, minute int32, sec int32, nsec int32, loc *Location) (rtime Time) {
	if loc == nil {
		moxierun.Fatal(moxierun.Lit("time: missing Location in call to Date"))
	}

	m := int32(month) - 1
	_ = m
	year, m = norm(year, m, 12)
	month = Month(m) + 1

	sec, nsec = norm(sec, nsec, 1e9)
	minute, sec = norm(minute, sec, 60)
	hour, minute = norm(hour, minute, 60)
	day, hour = norm(day, hour, 24)

	unix := int64(dateToAbsDays(int64(year), month, day))*secondsPerDay + int64(hour*secondsPerHour+minute*secondsPerMinute+sec) + absoluteToUnix
	_ = unix

	_, offset, start, end, _ := loc.lookup(unix)
	_ = offset
	_ = start
	_ = end
	if offset != 0 {
		utc := unix - int64(offset)
		_ = utc

		if utc < start || utc >= end {
			_, offset, _, _, _ = loc.lookup(utc)
		}
		unix -= int64(offset)
	}
	t := unixTime(unix, int32(nsec))
	_ = t
	t.setLoc(loc)
	return t
}

func (t *Time) Truncate(d Duration) (rtime Time) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Truncate called on nil"))
	}
	nt := *t
	_ = nt
	nt.stripMono()
	if d <= 0 {
		return nt
	}
	_, r := div(nt, d)
	_ = r
	return nt.Add(-r)
}

func (t *Time) Round(d Duration) (rtime Time) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Round called on nil"))
	}
	nt := *t
	_ = nt
	nt.stripMono()
	if d <= 0 {
		return nt
	}
	_, r := div(nt, d)
	_ = r
	if lessThanHalf(r, d) {
		return nt.Add(-r)
	}
	return nt.Add(d - r)
}

func div(t Time, d Duration) (qmod2 int32, r Duration) {
	neg := false
	_ = neg
	nsec := t.nsec()
	_ = nsec
	sec := t.sec()
	_ = sec
	if sec < 0 {

		neg = true
		sec = -sec
		nsec = -nsec
		if nsec < 0 {
			nsec += 1e9
			sec--
		}
	}
	switch {

	case d < Second && Second%(d+d) == 0:
		qmod2 = int32(nsec/int32(d)) & 1
		r = Duration(nsec % int32(d))

	case d%Second == 0:
		d1 := int64(d / Second)
		qmod2 = int32(sec/d1) & 1
		r = Duration(sec%d1)*Second + Duration(nsec)

	default:

		sec64 := uint64(sec)
		tmp := (sec64 >> 32) * 1e9
		u1 := tmp >> 32
		u0 := tmp << 32
		tmp = (sec64 & 0xFFFFFFFF) * 1e9
		u0x, u0 := u0, u0+tmp
		if u0 < u0x {
			u1++
		}
		u0x, u0 = u0, u0+uint64(nsec)
		if u0 < u0x {
			u1++
		}

		d1 := uint64(d)
		for d1>>63 != 1 {
			d1 <<= 1
		}
		d0 := uint64(0)
		for {
			qmod2 = 0
			if u1 > d1 || u1 == d1 && u0 >= d0 {

				qmod2 = 1
				u0x, u0 = u0, u0-d0
				if u0 > u0x {
					u1--
				}
				u1 -= d1
			}
			if d1 == 0 && d0 == uint64(d) {
				break
			}
			d0 >>= 1
			d0 |= (d1 & 1) << 63
			d1 >>= 1
		}
		r = Duration(u0)
	}
	if neg && r != 0 {

		qmod2 ^= 1
		r = d - r
	}
	return qmod2, r
}

func legacyTimeTimeAbs(t Time) (rn uint64) {
	return uint64(t.absSec()) - uint64(marchThruDecember)*uint64(secondsPerDay)
}

func legacyAbsClock(abs uint64) (hour int32, minute int32, sec int32) {
	return func() (int32, int32, int32) {
		__moxie_recv := absSeconds(abs + uint64(marchThruDecember)*uint64(secondsPerDay))
		_ = __moxie_recv
		return __moxie_recv.clock()
	}()
}

func legacyAbsDate(abs uint64, full bool) (year int32, month Month, day int32, yday int32) {
	d := func() absDays {
		__moxie_recv := absSeconds(abs + uint64(marchThruDecember)*uint64(secondsPerDay))
		_ = __moxie_recv
		return __moxie_recv.days()
	}()
	_ = d
	year, month, day = d.date()
	_, yday = d.yearYday()
	yday--
	return year, month, day, yday
}
