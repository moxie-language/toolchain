package time

import (
	"moxieout/errors"
	"moxieout/moxierun"
)

func (t *Time) appendFormatRFC3339(b []byte, nanos bool) (rb []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).appendFormatRFC3339 called on nil"))
	}
	_, offset, abs := t.locabs()
	_ = offset
	_ = abs

	year, month, day := func() (int32, Month, int32) {
		__moxie_recv := abs.days()
		_ = __moxie_recv
		return __moxie_recv.date()
	}()
	_ = year
	_ = month
	_ = day
	b = appendInt(b, year, 4)
	b = moxierun.Push(b, '-')
	b = appendInt(b, int32(month), 2)
	b = moxierun.Push(b, '-')
	b = appendInt(b, day, 2)
	b = moxierun.Push(b, 'T')

	hour, minute, sec := abs.clock()
	_ = hour
	_ = minute
	_ = sec
	b = appendInt(b, hour, 2)
	b = moxierun.Push(b, ':')
	b = appendInt(b, minute, 2)
	b = moxierun.Push(b, ':')
	b = appendInt(b, sec, 2)
	if nanos {
		std := stdFracSecond(stdFracSecond9, 9, '.')
		_ = std
		b = appendNano(b, t.Nanosecond(), std)
	}
	if offset == 0 {
		return []byte(moxierun.Push(b, 'Z'))
	}

	zt := offset / 60
	_ = zt
	if zt < 0 {
		b = moxierun.Push(b, '-')
		zt = -zt
	} else {
		b = moxierun.Push(b, '+')
	}
	b = appendInt(b, zt/60, 2)
	b = moxierun.Push(b, ':')
	b = appendInt(b, zt%60, 2)
	return []byte(b)
}

func (t *Time) appendStrictRFC3339(b []byte) (rb []byte, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).appendStrictRFC3339 called on nil"))
	}
	var n0 int32 = int32(len(b))
	_ = n0
	b = t.appendFormatRFC3339(b, true)

	num2 := func(d []byte) byte { return 10*(d[0]-'0') + (d[1] - '0') }
	_ = num2
	switch {
	case b[n0+int32(len(moxierun.Lit("9999")))] != '-':
		return []byte(b), errors.New(moxierun.Lit("year outside of range [0,9999]"))
	case b[int32(len(b))-1] != 'Z':
		c := b[int32(len(b))-int32(len(moxierun.Lit("Z07:00")))]
		if ('0' <= c && c <= '9') || num2(moxierun.Reslice(b, int32(int32(len(b))-int32(len(moxierun.Lit("07:00")))), int32(len(b)))) >= 24 {
			return []byte(b), errors.New(moxierun.Lit("timezone hour outside of range [0,23]"))
		}
	}
	return []byte(b), nil
}

func parseRFC3339(s []byte, local *Location) (rtime Time, rok bool) {

	ok := true
	_ = ok
	parseUint := func(p []byte, lo int32, hi int32) (x int32) {
		for _, c := range []byte(p) {
			_ = c
			if c < '0' || '9' < c {
				ok = false
				return lo
			}
			x = x*10 + int32(c) - '0'
		}
		if x < lo || hi < x {
			ok = false
			return lo
		}
		return x
	}
	_ = parseUint

	if int32(len(s)) < int32(len(moxierun.Lit("2006-01-02T15:04:05"))) {
		return Time{}, false
	}
	year := parseUint(moxierun.Reslice(s, int32(0), int32(4)), 0, 9999)
	_ = year
	month := parseUint(moxierun.Reslice(s, int32(5), int32(7)), 1, 12)
	_ = month
	day := parseUint(moxierun.Reslice(s, int32(8), int32(10)), 1, daysIn(Month(month), year))
	_ = day
	hour := parseUint(moxierun.Reslice(s, int32(11), int32(13)), 0, 23)
	_ = hour
	minute := parseUint(moxierun.Reslice(s, int32(14), int32(16)), 0, 59)
	_ = minute
	sec := parseUint(moxierun.Reslice(s, int32(17), int32(19)), 0, 59)
	_ = sec
	if !ok || !(s[4] == '-' && s[7] == '-' && s[10] == 'T' && s[13] == ':' && s[16] == ':') {
		return Time{}, false
	}

	pos := int32(19)
	_ = pos

	var nsec int32
	_ = nsec
	if int32(len(s))-pos >= 2 && s[pos] == '.' && isDigit(s, pos+1) {
		n := pos + 2
		_ = n
		for ; n < int32(len(s)) && isDigit(s, n); n++ {
		}
		nsec, _, _ = parseNanoseconds(moxierun.Reslice(s, int32(pos), int32(n)), n-pos)
		pos = n
	}

	t := Date(year, Month(month), day, hour, minute, sec, nsec, UTC())
	_ = t
	if int32(len(s))-pos != 1 || s[pos] != 'Z' {
		if int32(len(s))-pos != int32(len(moxierun.Lit("-07:00"))) {
			return Time{}, false
		}
		hr := parseUint(moxierun.Reslice(s, int32(pos+1), int32(pos+3)), 0, 23)
		_ = hr
		mm := parseUint(moxierun.Reslice(s, int32(pos+4), int32(pos+6)), 0, 59)
		_ = mm
		if !ok || !((s[pos] == '-' || s[pos] == '+') && s[pos+3] == ':') {
			return Time{}, false
		}
		zoneOffset := (hr*60 + mm) * 60
		_ = zoneOffset
		if s[pos] == '-' {
			zoneOffset *= -1
		}
		t.addSec(-int64(zoneOffset))

		if _, offset, _, _, _ := local.lookup(t.unixSec()); offset == zoneOffset {
			t.setLoc(local)
		} else {
			t.setLoc(FixedZone(moxierun.Lit(""), zoneOffset))
		}
	}
	return t, true
}

func parseStrictRFC3339(b []byte) (rtime Time, rerr error) {
	t, ok := parseRFC3339(b, Local())
	_ = t
	_ = ok
	if !ok {
		pt, perr := Parse(RFC3339, []byte(b))
		_ = pt
		_ = perr
		if perr != nil {
			return Time{}, perr
		}

		num2 := func(d []byte) byte {
			return 10*(d[0]-'0') + (d[1] - '0')
		}
		_ = num2
		switch {

		case true:
			return pt, nil
		case b[int32(len(moxierun.Lit("2006-01-02T")))+1] == ':':
			return Time{}, &ParseError{RFC3339, []byte(b), moxierun.Lit("15"), []byte(moxierun.Reslice(moxierun.Reslice(b, int32(int32(len(moxierun.Lit("2006-01-02T")))), int32(len(b))), int32(0), int32(1))), moxierun.Lit("")}
		case b[int32(len(moxierun.Lit("2006-01-02T15:04:05")))] == ',':
			return Time{}, &ParseError{RFC3339, []byte(b), moxierun.Lit("."), moxierun.Lit(","), moxierun.Lit("")}
		case b[int32(len(b))-1] != 'Z':
			switch {
			case num2(moxierun.Reslice(b, int32(int32(len(b))-int32(len(moxierun.Lit("07:00")))), int32(len(b)))) >= 24:
				return Time{}, &ParseError{RFC3339, []byte(b), moxierun.Lit("Z07:00"), []byte(moxierun.Reslice(b, int32(int32(len(b))-int32(len(moxierun.Lit("Z07:00")))), int32(len(b)))), moxierun.Lit(": timezone hour out of range")}
			case num2(moxierun.Reslice(b, int32(int32(len(b))-int32(len(moxierun.Lit("00")))), int32(len(b)))) >= 60:
				return Time{}, &ParseError{RFC3339, []byte(b), moxierun.Lit("Z07:00"), []byte(moxierun.Reslice(b, int32(int32(len(b))-int32(len(moxierun.Lit("Z07:00")))), int32(len(b)))), moxierun.Lit(": timezone minute out of range")}
			}
		default:
			return Time{}, &ParseError{RFC3339, []byte(b), RFC3339, []byte(b), moxierun.Lit("")}
		}
	}
	return t, nil
}
