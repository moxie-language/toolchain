package time

import (
	"moxieout/errors"
	"moxieout/internal/stringslite"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

var Layout = moxierun.Lit("01/02 03:04:05PM '06 -0700")

var ANSIC = moxierun.Lit("Mon Jan _2 15:04:05 2006")

var UnixDate = moxierun.Lit("Mon Jan _2 15:04:05 MST 2006")

var RubyDate = moxierun.Lit("Mon Jan 02 15:04:05 -0700 2006")

var RFC822 = moxierun.Lit("02 Jan 06 15:04 MST")

var RFC822Z = moxierun.Lit("02 Jan 06 15:04 -0700")

var RFC850 = moxierun.Lit("Monday, 02-Jan-06 15:04:05 MST")

var RFC1123 = moxierun.Lit("Mon, 02 Jan 2006 15:04:05 MST")

var RFC1123Z = moxierun.Lit("Mon, 02 Jan 2006 15:04:05 -0700")

var RFC3339 = moxierun.Lit("2006-01-02T15:04:05Z07:00")

var RFC3339Nano = moxierun.Lit("2006-01-02T15:04:05.999999999Z07:00")

var Kitchen = moxierun.Lit("3:04PM")

var Stamp = moxierun.Lit("Jan _2 15:04:05")

var StampMilli = moxierun.Lit("Jan _2 15:04:05.000")

var StampMicro = moxierun.Lit("Jan _2 15:04:05.000000")

var StampNano = moxierun.Lit("Jan _2 15:04:05.000000000")

var DateTime = moxierun.Lit("2006-01-02 15:04:05")

var DateOnly = moxierun.Lit("2006-01-02")

var TimeOnly = moxierun.Lit("15:04:05")

const (
	_                        = 0
	stdLongMonth             = 1 + 1<<8
	stdMonth                 = 2 + 1<<8
	stdNumMonth              = 3 + 1<<8
	stdZeroMonth             = 4 + 1<<8
	stdLongWeekDay           = 5 + 1<<8
	stdWeekDay               = 6 + 1<<8
	stdDay                   = 7 + 1<<8
	stdUnderDay              = 8 + 1<<8
	stdZeroDay               = 9 + 1<<8
	stdUnderYearDay          = 10 + 1<<9
	stdZeroYearDay           = 11 + 1<<9
	stdHour                  = 12 + 1<<10
	stdHour12                = 13 + 1<<10
	stdZeroHour12            = 14 + 1<<10
	stdMinute                = 15 + 1<<10
	stdZeroMinute            = 16 + 1<<10
	stdSecond                = 17 + 1<<10
	stdZeroSecond            = 18 + 1<<10
	stdLongYear              = 19 + 1<<8
	stdYear                  = 20 + 1<<8
	stdPM                    = 21 + 1<<10
	stdpm                    = 22 + 1<<10
	stdTZ                    = 23
	stdISO8601TZ             = 24
	stdISO8601SecondsTZ      = 25
	stdISO8601ShortTZ        = 26
	stdISO8601ColonTZ        = 27
	stdISO8601ColonSecondsTZ = 28
	stdNumTZ                 = 29
	stdNumSecondsTz          = 30
	stdNumShortTZ            = 31
	stdNumColonTZ            = 32
	stdNumColonSecondsTZ     = 33
	stdFracSecond0           = 34
	stdFracSecond9           = 35
)

var stdArgShift int32 = 16

var stdSeparatorShift int32 = 28

var stdMask int32 = 1<<stdArgShift - 1

var stdNeedDate int32 = 1 << 8

var stdNeedYday int32 = 1 << 9

var stdNeedClock int32 = 1 << 10

func _std0x() (rint32 []int32) {
	return []int32{stdZeroMonth, stdZeroDay, stdZeroHour12, stdZeroMinute, stdZeroSecond, stdYear}
}

func startsWithLowerCase(str []byte) (rok bool) {
	if int32(len(str)) == 0 {
		return false
	}
	c := str[0]
	_ = c
	return 'a' <= c && c <= 'z'
}

func nextStdChunk(layout []byte) (prefix []byte, std int32, suffix []byte) {
	for i := int32(0); i < int32(len(layout)); i++ {
		switch c := int32(layout[i]); c {
		case 'J':
			if int32(len(layout)) >= i+3 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+3)), moxierun.Lit("Jan")) {
				if int32(len(layout)) >= i+7 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+7)), moxierun.Lit("January")) {
					return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdLongMonth, []byte(moxierun.Reslice(layout, int32(i+7), int32(len(layout))))
				}
				if !startsWithLowerCase(moxierun.Reslice(layout, int32(i+3), int32(len(layout)))) {
					return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdMonth, []byte(moxierun.Reslice(layout, int32(i+3), int32(len(layout))))
				}
			}
		case 'M':
			if int32(len(layout)) >= i+3 {
				if moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+3)), moxierun.Lit("Mon")) {
					if int32(len(layout)) >= i+6 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+6)), moxierun.Lit("Monday")) {
						return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdLongWeekDay, []byte(moxierun.Reslice(layout, int32(i+6), int32(len(layout))))
					}
					if !startsWithLowerCase(moxierun.Reslice(layout, int32(i+3), int32(len(layout)))) {
						return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdWeekDay, []byte(moxierun.Reslice(layout, int32(i+3), int32(len(layout))))
					}
				}
				if moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+3)), moxierun.Lit("MST")) {
					return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdTZ, []byte(moxierun.Reslice(layout, int32(i+3), int32(len(layout))))
				}
			}
		case '0':
			if int32(len(layout)) >= i+2 && '1' <= layout[i+1] && layout[i+1] <= '6' {
				s0x := _std0x()
				_ = s0x
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), s0x[layout[i+1]-'1'], []byte(moxierun.Reslice(layout, int32(i+2), int32(len(layout))))
			}
			if int32(len(layout)) >= i+3 && layout[i+1] == '0' && layout[i+2] == '2' {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdZeroYearDay, []byte(moxierun.Reslice(layout, int32(i+3), int32(len(layout))))
			}
		case '1':
			if int32(len(layout)) >= i+2 && layout[i+1] == '5' {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdHour, []byte(moxierun.Reslice(layout, int32(i+2), int32(len(layout))))
			}
			return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdNumMonth, []byte(moxierun.Reslice(layout, int32(i+1), int32(len(layout))))
		case '2':
			if int32(len(layout)) >= i+4 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+4)), moxierun.Lit("2006")) {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdLongYear, []byte(moxierun.Reslice(layout, int32(i+4), int32(len(layout))))
			}
			return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdDay, []byte(moxierun.Reslice(layout, int32(i+1), int32(len(layout))))
		case '_':
			if int32(len(layout)) >= i+2 && layout[i+1] == '2' {

				if int32(len(layout)) >= i+5 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i+1), int32(i+5)), moxierun.Lit("2006")) {
					return []byte(moxierun.Reslice(layout, int32(0), int32(i+1))), stdLongYear, []byte(moxierun.Reslice(layout, int32(i+5), int32(len(layout))))
				}
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdUnderDay, []byte(moxierun.Reslice(layout, int32(i+2), int32(len(layout))))
			}
			if int32(len(layout)) >= i+3 && layout[i+1] == '_' && layout[i+2] == '2' {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdUnderYearDay, []byte(moxierun.Reslice(layout, int32(i+3), int32(len(layout))))
			}
		case '3':
			return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdHour12, []byte(moxierun.Reslice(layout, int32(i+1), int32(len(layout))))
		case '4':
			return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdMinute, []byte(moxierun.Reslice(layout, int32(i+1), int32(len(layout))))
		case '5':
			return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdSecond, []byte(moxierun.Reslice(layout, int32(i+1), int32(len(layout))))
		case 'P':
			if int32(len(layout)) >= i+2 && layout[i+1] == 'M' {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdPM, []byte(moxierun.Reslice(layout, int32(i+2), int32(len(layout))))
			}
		case 'p':
			if int32(len(layout)) >= i+2 && layout[i+1] == 'm' {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdpm, []byte(moxierun.Reslice(layout, int32(i+2), int32(len(layout))))
			}
		case '-':
			if int32(len(layout)) >= i+7 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+7)), moxierun.Lit("-070000")) {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdNumSecondsTz, []byte(moxierun.Reslice(layout, int32(i+7), int32(len(layout))))
			}
			if int32(len(layout)) >= i+9 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+9)), moxierun.Lit("-07:00:00")) {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdNumColonSecondsTZ, []byte(moxierun.Reslice(layout, int32(i+9), int32(len(layout))))
			}
			if int32(len(layout)) >= i+5 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+5)), moxierun.Lit("-0700")) {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdNumTZ, []byte(moxierun.Reslice(layout, int32(i+5), int32(len(layout))))
			}
			if int32(len(layout)) >= i+6 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+6)), moxierun.Lit("-07:00")) {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdNumColonTZ, []byte(moxierun.Reslice(layout, int32(i+6), int32(len(layout))))
			}
			if int32(len(layout)) >= i+3 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+3)), moxierun.Lit("-07")) {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdNumShortTZ, []byte(moxierun.Reslice(layout, int32(i+3), int32(len(layout))))
			}
		case 'Z':
			if int32(len(layout)) >= i+7 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+7)), moxierun.Lit("Z070000")) {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdISO8601SecondsTZ, []byte(moxierun.Reslice(layout, int32(i+7), int32(len(layout))))
			}
			if int32(len(layout)) >= i+9 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+9)), moxierun.Lit("Z07:00:00")) {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdISO8601ColonSecondsTZ, []byte(moxierun.Reslice(layout, int32(i+9), int32(len(layout))))
			}
			if int32(len(layout)) >= i+5 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+5)), moxierun.Lit("Z0700")) {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdISO8601TZ, []byte(moxierun.Reslice(layout, int32(i+5), int32(len(layout))))
			}
			if int32(len(layout)) >= i+6 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+6)), moxierun.Lit("Z07:00")) {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdISO8601ColonTZ, []byte(moxierun.Reslice(layout, int32(i+6), int32(len(layout))))
			}
			if int32(len(layout)) >= i+3 && moxierun.BytesEqual(moxierun.Reslice(layout, int32(i), int32(i+3)), moxierun.Lit("Z07")) {
				return []byte(moxierun.Reslice(layout, int32(0), int32(i))), stdISO8601ShortTZ, []byte(moxierun.Reslice(layout, int32(i+3), int32(len(layout))))
			}
		case '.', ',':
			if i+1 < int32(len(layout)) && (layout[i+1] == '0' || layout[i+1] == '9') {
				ch := layout[i+1]
				_ = ch
				var j int32 = i + 1
				_ = j
				for j < int32(len(layout)) && layout[j] == ch {
					j++
				}

				if !isDigit(layout, j) {
					var code int32 = stdFracSecond0
					_ = code
					if layout[i+1] == '9' {
						code = stdFracSecond9
					}
					sd := stdFracSecond(code, j-(i+1), c)
					_ = sd
					return []byte(moxierun.Reslice(layout, int32(0), int32(i))), sd, []byte(moxierun.Reslice(layout, int32(j), int32(len(layout))))
				}
			}
		}
	}
	return []byte(layout), 0, moxierun.Lit("")
}

func _longDayNames() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("Sunday"), moxierun.Lit("Monday"), moxierun.Lit("Tuesday"), moxierun.Lit("Wednesday"), moxierun.Lit("Thursday"), moxierun.Lit("Friday"), moxierun.Lit("Saturday")}
}

func _shortDayNames() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("Sun"), moxierun.Lit("Mon"), moxierun.Lit("Tue"), moxierun.Lit("Wed"), moxierun.Lit("Thu"), moxierun.Lit("Fri"), moxierun.Lit("Sat")}
}

func _shortMonthNames() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("Jan"), moxierun.Lit("Feb"), moxierun.Lit("Mar"), moxierun.Lit("Apr"), moxierun.Lit("May"), moxierun.Lit("Jun"), moxierun.Lit("Jul"), moxierun.Lit("Aug"), moxierun.Lit("Sep"), moxierun.Lit("Oct"), moxierun.Lit("Nov"), moxierun.Lit("Dec")}
}

func _longMonthNames() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("January"), moxierun.Lit("February"), moxierun.Lit("March"), moxierun.Lit("April"), moxierun.Lit("May"), moxierun.Lit("June"), moxierun.Lit("July"), moxierun.Lit("August"), moxierun.Lit("September"), moxierun.Lit("October"), moxierun.Lit("November"), moxierun.Lit("December")}
}

func match(s1 []byte, s2 []byte) (rok bool) {
	for i := int32(0); i < int32(len(s1)); i++ {
		c1 := s1[i]
		_ = c1
		c2 := s2[i]
		_ = c2
		if c1 != c2 {

			c1 |= 'a' - 'A'
			c2 |= 'a' - 'A'
			if c1 != c2 || c1 < 'a' || c1 > 'z' {
				return false
			}
		}
	}
	return true
}

func lookup(tab [][]byte, val []byte) (rn int32, rb []byte, rerr error) {
	rn, n, rerr := lookupAt(tab, val, 0)
	_ = rn
	_ = n
	_ = rerr
	if rerr != nil {
		return -1, []byte(val), rerr
	}
	return rn, []byte(moxierun.Reslice(val, int32(n), int32(len(val)))), nil
}

func lookupAt(tab [][]byte, val []byte, vp int32) (rn int32, nvp int32, rerr error) {
	for __moxie_i, v := range tab {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if int32(len(val))-vp >= int32(len(v)) && match(moxierun.Reslice(val, int32(vp), int32(vp+int32(len(v)))), v) {
			return i, vp + int32(len(v)), nil
		}
	}
	return -1, vp, errBad
}

func appendInt(b []byte, x int32, width int32) (rb []byte) {
	u := uint32(x)
	_ = u
	if x < 0 {
		b = moxierun.Push(b, '-')
		u = uint32(-x)
	}

	utod := func(dv uint32) byte { return '0' + byte(dv) }
	_ = utod
	switch {
	case width == 2 && u < 1e2:
		return []byte(moxierun.Push(b, utod(u/1e1), utod(u%1e1)))
	case width == 4 && u < 1e4:
		return []byte(moxierun.Push(b, utod(u/1e3), utod(u/1e2%1e1), utod(u/1e1%1e1), utod(u%1e1)))
	}

	var n int32
	_ = n
	if u == 0 {
		n = 1
	}
	for u2 := u; u2 > 0; u2 /= 10 {
		n++
	}

	for pad := width - n; pad > 0; pad-- {
		b = moxierun.Push(b, '0')
	}

	if int32(len(b))+n <= int32(cap(b)) {
		b = moxierun.Resize(b, int32(len(b))+n)
	} else {
		b = moxierun.Push(b, make([]byte, n)...)
	}
	var i int32 = int32(len(b)) - 1
	_ = i
	for u >= 10 && i > 0 {
		q := u / 10
		_ = q
		b[i] = utod(u - q*10)
		u = q
		i--
	}
	b[i] = utod(u)
	return []byte(b)
}

var errAtoi error

func atoi(s []byte) (x int32, err error) {
	neg := false
	_ = neg
	if int32(len(s)) > 0 && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		s = moxierun.Reslice(s, int32(1), int32(len(s)))
	}
	q, rem, err := leadingInt(s)
	_ = q
	_ = rem
	_ = err
	x = int32(q)
	if err != nil || int32(len(rem)) > 0 {
		return 0, errAtoi
	}
	if neg {
		x = -x
	}
	return x, nil
}

func stdFracSecond(code int32, n int32, c int32) (rn int32) {

	if c == '.' {
		return code | ((n & 0xfff) << stdArgShift)
	}
	return code | ((n & 0xfff) << stdArgShift) | 1<<stdSeparatorShift
}

func digitsLen(std int32) (rn int32) { return (std >> stdArgShift) & 0xfff }

func separator(std int32) (rn byte) {
	if (std >> stdSeparatorShift) == 0 {
		return '.'
	}
	return ','
}

func appendNano(b []byte, nanosec int32, std int32) (rb []byte) {
	trim := std&stdMask == stdFracSecond9
	_ = trim
	n := digitsLen(std)
	_ = n
	if trim && (n == 0 || nanosec == 0) {
		return []byte(b)
	}
	dot := separator(std)
	_ = dot
	b = moxierun.Push(b, dot)
	b = appendInt(b, nanosec, 9)
	if n < 9 {
		b = moxierun.Resize(b, int32(len(b))-9+n)
	}
	if trim {
		for int32(len(b)) > 0 && b[int32(len(b))-1] == '0' {
			b = moxierun.Resize(b, int32(len(b))-1)
		}
		if int32(len(b)) > 0 && b[int32(len(b))-1] == dot {
			b = moxierun.Resize(b, int32(len(b))-1)
		}
	}
	return []byte(b)
}

func (t Time) String() (rs string) {
	s := t.Format(moxierun.Lit("2006-01-02 15:04:05.999999999 -0700 MST"))
	_ = s

	if t.wall&hasMonotonic != 0 {
		m2 := uint64(t.ext)
		_ = m2
		sign := byte('+')
		_ = sign
		if t.ext < 0 {
			sign = '-'
			m2 = -m2
		}
		m1, m2 := m2/1e9, m2%1e9
		_ = m1
		_ = m2
		m0, m1 := m1/1e9, m1%1e9
		_ = m0
		_ = m1
		buf := make([]byte, 0, 24)
		_ = buf
		buf = moxierun.Push(buf, moxierun.Lit(" m=")...)
		buf = moxierun.Push(buf, sign)
		var wid int32 = 0
		_ = wid
		if m0 != 0 {
			buf = appendInt(buf, int32(m0), 0)
			wid = 9
		}
		buf = appendInt(buf, int32(m1), wid)
		buf = moxierun.Push(buf, '.')
		buf = appendInt(buf, int32(m2), 9)
		s = moxierun.Concat([]byte(s), []byte(buf))
	}
	return string(s)
}

func (t *Time) GoString() (rb []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).GoString called on nil"))
	}
	abs := t.absSec()
	_ = abs
	year, month, day := func() (int32, Month, int32) {
		__moxie_recv := abs.days()
		_ = __moxie_recv
		return __moxie_recv.date()
	}()
	_ = year
	_ = month
	_ = day
	hour, minute, second := abs.clock()
	_ = hour
	_ = minute
	_ = second
	buf := make([]byte, 0, int32(len(moxierun.Lit("time.Date(9999, time.September, 31, 23, 59, 59, 999999999, time.Local)"))))
	_ = buf
	buf = moxierun.Push(buf, moxierun.Lit("time.Date(")...)
	buf = appendInt(buf, year, 0)
	if January <= month && month <= December {
		buf = moxierun.Push(buf, moxierun.Lit(", time.")...)
		lmn := _longMonthNames()
		_ = lmn
		buf = moxierun.Push(buf, lmn[month-1]...)
	} else {

		buf = appendInt(buf, int32(month), 0)
	}
	buf = moxierun.Push(buf, moxierun.Lit(", ")...)
	buf = appendInt(buf, day, 0)
	buf = moxierun.Push(buf, moxierun.Lit(", ")...)
	buf = appendInt(buf, hour, 0)
	buf = moxierun.Push(buf, moxierun.Lit(", ")...)
	buf = appendInt(buf, minute, 0)
	buf = moxierun.Push(buf, moxierun.Lit(", ")...)
	buf = appendInt(buf, second, 0)
	buf = moxierun.Push(buf, moxierun.Lit(", ")...)
	buf = appendInt(buf, t.Nanosecond(), 0)
	buf = moxierun.Push(buf, moxierun.Lit(", ")...)
	switch loc := t.Location(); loc {
	case UTC(), nil:
		buf = moxierun.Push(buf, moxierun.Lit("time.UTC")...)
	case Local():
		buf = moxierun.Push(buf, moxierun.Lit("time.Local")...)
	default:

		buf = moxierun.Push(buf, moxierun.Lit(`time.Location(`)...)
		buf = moxierun.Push(buf, quote(loc.name)...)
		buf = moxierun.Push(buf, ')')
	}
	buf = moxierun.Push(buf, ')')
	return []byte([]byte(buf))
}

func (t *Time) Format(layout []byte) (rb []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).Format called on nil"))
	}
	var need int32 = int32(len(layout)) + 10
	_ = need
	if need < 64 {
		need = 64
	}
	b := make([]byte, 0, need)
	_ = b
	b = t.AppendFormat(b, layout)
	return []byte([]byte(b))
}

func (t *Time) AppendFormat(b []byte, layout []byte) (rb []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).AppendFormat called on nil"))
	}

	switch {
	case moxierun.BytesEqual(layout,
		RFC3339):
		return []byte(t.appendFormatRFC3339(b, false))
	case moxierun.BytesEqual(layout,

		RFC3339Nano):
		return []byte(t.appendFormatRFC3339(b, true))
	default:
		return []byte(t.appendFormat(b, layout))
	}
	panic("moxie: unreachable")
}

func (t *Time) appendFormat(b []byte, layout []byte) (rb []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Time).appendFormat called on nil"))
	}
	name, offset, abs := t.locabs()
	_ = name
	_ = offset
	_ = abs
	days := abs.days()
	_ = days
	var (
		year   int32 = -1
		month  Month
		day    int32
		yday   int32 = -1
		hour   int32 = -1
		minute int32
		sec    int32
	)
	_ = year
	_ = month
	_ = day
	_ = yday
	_ = hour
	_ = minute
	_ = sec

	for int32(len(layout)) != 0 {
		prefix, std, suffix := nextStdChunk(layout)
		_ = prefix
		_ = std
		_ = suffix
		if int32(len(prefix)) != 0 {
			b = moxierun.Push(b, prefix...)
		}
		if std == 0 {
			break
		}
		layout = suffix

		if year < 0 && std&stdNeedDate != 0 {
			year, month, day = days.date()
		}
		if yday < 0 && std&stdNeedYday != 0 {
			_, yday = days.yearYday()
		}

		if hour < 0 && std&stdNeedClock != 0 {
			hour, minute, sec = abs.clock()
		}
		switch std & stdMask {
		case stdYear:
			y := year
			if y < 0 {
				y = -y
			}
			b = appendInt(b, y%100, 2)
		case stdLongYear:
			b = appendInt(b, year, 4)
		case stdMonth:
			b = moxierun.Push(b, []byte(month.String()[:3])...)
		case stdLongMonth:
			m := month.String()
			b = moxierun.Push(b, []byte(m)...)
		case stdNumMonth:
			b = appendInt(b, int32(month), 0)
		case stdZeroMonth:
			b = appendInt(b, int32(month), 2)
		case stdWeekDay:
			b = moxierun.Push(b, []byte(func() string {
				__moxie_recv := days.weekday()
				_ = __moxie_recv
				return __moxie_recv.String()
			}()[:3])...)
		case stdLongWeekDay:
			s := func() string {
				__moxie_recv := days.weekday()
				_ = __moxie_recv
				return __moxie_recv.String()
			}()
			b = moxierun.Push(b, []byte(s)...)
		case stdDay:
			b = appendInt(b, day, 0)
		case stdUnderDay:
			if day < 10 {
				b = moxierun.Push(b, ' ')
			}
			b = appendInt(b, day, 0)
		case stdZeroDay:
			b = appendInt(b, day, 2)
		case stdUnderYearDay:
			if yday < 100 {
				b = moxierun.Push(b, ' ')
				if yday < 10 {
					b = moxierun.Push(b, ' ')
				}
			}
			b = appendInt(b, yday, 0)
		case stdZeroYearDay:
			b = appendInt(b, yday, 3)
		case stdHour:
			b = appendInt(b, hour, 2)
		case stdHour12:

			hr := hour % 12
			if hr == 0 {
				hr = 12
			}
			b = appendInt(b, hr, 0)
		case stdZeroHour12:

			hr := hour % 12
			if hr == 0 {
				hr = 12
			}
			b = appendInt(b, hr, 2)
		case stdMinute:
			b = appendInt(b, minute, 0)
		case stdZeroMinute:
			b = appendInt(b, minute, 2)
		case stdSecond:
			b = appendInt(b, sec, 0)
		case stdZeroSecond:
			b = appendInt(b, sec, 2)
		case stdPM:
			if hour >= 12 {
				b = moxierun.Push(b, moxierun.Lit("PM")...)
			} else {
				b = moxierun.Push(b, moxierun.Lit("AM")...)
			}
		case stdpm:
			if hour >= 12 {
				b = moxierun.Push(b, moxierun.Lit("pm")...)
			} else {
				b = moxierun.Push(b, moxierun.Lit("am")...)
			}
		case stdISO8601TZ, stdISO8601ColonTZ, stdISO8601SecondsTZ, stdISO8601ShortTZ, stdISO8601ColonSecondsTZ, stdNumTZ, stdNumColonTZ, stdNumSecondsTz, stdNumShortTZ, stdNumColonSecondsTZ:

			if offset == 0 && (std == stdISO8601TZ || std == stdISO8601ColonTZ || std == stdISO8601SecondsTZ || std == stdISO8601ShortTZ || std == stdISO8601ColonSecondsTZ) {
				b = moxierun.Push(b, 'Z')
				break
			}
			zt := offset / 60
			absoffset := offset
			if zt < 0 {
				b = moxierun.Push(b, '-')
				zt = -zt
				absoffset = -absoffset
			} else {
				b = moxierun.Push(b, '+')
			}
			b = appendInt(b, zt/60, 2)
			if std == stdISO8601ColonTZ || std == stdNumColonTZ || std == stdISO8601ColonSecondsTZ || std == stdNumColonSecondsTZ {
				b = moxierun.Push(b, ':')
			}
			if std != stdNumShortTZ && std != stdISO8601ShortTZ {
				b = appendInt(b, zt%60, 2)
			}

			if std == stdISO8601SecondsTZ || std == stdNumSecondsTz || std == stdNumColonSecondsTZ || std == stdISO8601ColonSecondsTZ {
				if std == stdNumColonSecondsTZ || std == stdISO8601ColonSecondsTZ {
					b = moxierun.Push(b, ':')
				}
				b = appendInt(b, absoffset%60, 2)
			}
		case stdTZ:
			if int32(len(name)) != 0 {
				b = moxierun.Push(b, name...)
				break
			}

			zt := offset / 60
			if zt < 0 {
				b = moxierun.Push(b, '-')
				zt = -zt
			} else {
				b = moxierun.Push(b, '+')
			}
			b = appendInt(b, zt/60, 2)
			b = appendInt(b, zt%60, 2)
		case stdFracSecond0, stdFracSecond9:
			b = appendNano(b, t.Nanosecond(), std)
		}
	}
	return []byte(b)
}

var errBad error

type ParseError struct {
	Layout     []byte
	Value      []byte
	LayoutElem []byte
	ValueElem  []byte
	Message    []byte
}

func newParseError(layout []byte, value []byte, layoutElem []byte, valueElem []byte, message []byte) (rparseError *ParseError) {
	valueCopy := stringslite.Clone(value)
	_ = valueCopy
	valueElemCopy := stringslite.Clone(valueElem)
	_ = valueElemCopy
	return &ParseError{layout, valueCopy, layoutElem, valueElemCopy, message}
}

var lowerhex = moxierun.Lit("0123456789abcdef")

var runeSelf int32 = 0x80

var runeError = '\uFFFD'

func quote(s []byte) (rb []byte) {
	buf := make([]byte, 1, int32(len(s))+2)
	_ = buf
	buf[0] = '"'
	for i := int32(0); i < int32(len(s)); {
		c := rune(s[i])
		_ = c
		var width int32 = 1
		_ = width
		if c >= runeSelf {
			c, width = utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		}
		if c >= runeSelf || c < ' ' {
			if c == runeError {
				width = 1
				if i+2 < int32(len(s)) && s[i] == 0xEF && s[i+1] == 0xBF && s[i+2] == 0xBD {
					width = 3
				}
			}
			for j := int32(0); j < width; j++ {
				buf = moxierun.Push(buf, moxierun.Lit(`\x`)...)
				buf = moxierun.Push(buf, lowerhex[s[i+j]>>4])
				buf = moxierun.Push(buf, lowerhex[s[i+j]&0xF])
			}
		} else {
			if c == '"' || c == '\\' {
				buf = moxierun.Push(buf, '\\')
			}
			buf = moxierun.Push(buf, byte(c))
		}
		i += width
	}
	buf = moxierun.Push(buf, '"')
	return []byte([]byte(buf))
}

func (e ParseError) Error() (rs string) {
	if int32(len(e.Message)) == 0 {
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("parsing time "), []byte(quote(e.Value)), moxierun.Lit(" as "), []byte(quote(e.Layout)), moxierun.Lit(": cannot parse "), []byte(quote(e.ValueElem)), moxierun.Lit(" as "), []byte(quote(e.LayoutElem))}))
	}
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("parsing time "), []byte(quote(e.Value)), []byte(e.Message)}))
}

func (e ParseError) String() (rs string) { return string(e.Error()) }

func isDigit(s []byte, i int32) (rok bool) {
	if int32(len(s)) <= i {
		return false
	}
	c := s[i]
	_ = c
	return '0' <= c && c <= '9'
}

func getnum(s []byte, fixed bool) (rn int32, rb []byte, rerr error) {
	rn, n, rerr := getnumAt(s, 0, fixed)
	_ = rn
	_ = n
	_ = rerr
	if rerr != nil {
		return 0, []byte(s), rerr
	}
	return rn, []byte(moxierun.Reslice(s, int32(n), int32(len(s)))), nil
}

func getnumAt(s []byte, i int32, fixed bool) (rn int32, ni int32, rerr error) {
	if !isDigit(s, i) {
		return 0, i, errBad
	}
	if !isDigit(s, i+1) {
		if fixed {
			return 0, i, errBad
		}
		return int32(s[i] - '0'), i + 1, nil
	}
	return int32(s[i]-'0')*10 + int32(s[i+1]-'0'), i + 2, nil
}

func getnum3(s []byte, fixed bool) (rn int32, rb []byte, rerr error) {
	rn, n, rerr := getnum3At(s, 0, fixed)
	_ = rn
	_ = n
	_ = rerr
	if rerr != nil {
		return 0, []byte(s), rerr
	}
	return rn, []byte(moxierun.Reslice(s, int32(n), int32(len(s)))), nil
}

func getnum3At(s []byte, at int32, fixed bool) (rn int32, ni int32, rerr error) {
	var n int32
	_ = n
	i := at
	_ = i
	for i-at < 3 && isDigit(s, i) {
		n = n*10 + int32(s[i]-'0')
		i++
	}
	if i == at || fixed && i-at != 3 {
		return 0, at, errBad
	}
	return n, i, nil
}

func cutspace(s []byte) (rb []byte) {
	return []byte(moxierun.Reslice(s, int32(cutspaceAt(s, 0)), int32(len(s))))
}

func cutspaceAt(s []byte, i int32) (ni int32) {
	for i < int32(len(s)) && s[i] == ' ' {
		i++
	}
	return i
}

func skip(value []byte, prefix []byte) (rb []byte, rerr error) {
	n, rerr := skipAt(value, 0, prefix)
	_ = n
	_ = rerr
	if rerr != nil {
		return []byte(value), rerr
	}
	return []byte(moxierun.Reslice(value, int32(n), int32(len(value)))), nil
}

func skipAt(value []byte, vp int32, prefix []byte) (nvp int32, rerr error) {
	pp := int32(0)
	_ = pp
	for pp < int32(len(prefix)) {
		if prefix[pp] == ' ' {
			if vp < int32(len(value)) && value[vp] != ' ' {
				return vp, errBad
			}
			pp = cutspaceAt(prefix, pp)
			vp = cutspaceAt(value, vp)
			continue
		}
		if vp == int32(len(value)) || value[vp] != prefix[pp] {
			return vp, errBad
		}
		pp++
		vp++
	}
	return vp, nil
}

func Parse(layout []byte, value []byte) (rtime Time, rerr error) {

	if moxierun.BytesEqual(layout, RFC3339) || moxierun.BytesEqual(layout, RFC3339Nano) {
		if t, ok := parseRFC3339(value, Local()); ok {
			return t, nil
		}
	}
	return parse(layout, value, UTC(), Local())
}

func ParseInLocation(layout []byte, value []byte, loc *Location) (rtime Time, rerr error) {

	if moxierun.BytesEqual(layout, RFC3339) || moxierun.BytesEqual(layout, RFC3339Nano) {
		if t, ok := parseRFC3339(value, loc); ok {
			return t, nil
		}
	}
	return parse(layout, value, loc, loc)
}

func parse(layout []byte, value []byte, defaultLocation *Location, local *Location) (rtime Time, rerr error) {
	alayout, avalue := layout, value
	_ = alayout
	_ = avalue
	rangeErrString := moxierun.Lit("")
	_ = rangeErrString
	amSet := false
	_ = amSet
	pmSet := false
	_ = pmSet

	var (
		year       int32
		month      int32 = -1
		day        int32 = -1
		yday       int32 = -1
		hour       int32
		minute     int32
		sec        int32
		nsec       int32
		z          *Location
		zoneOffset int32 = -1
		zoneName   []byte
	)
	_ = year
	_ = month
	_ = day
	_ = yday
	_ = hour
	_ = minute
	_ = sec
	_ = nsec
	_ = z
	_ = zoneOffset
	_ = zoneName

	vp := int32(0)
	_ = vp
	for {
		var err error
		_ = err
		prefix, std, suffix := nextStdChunk(layout)
		_ = prefix
		_ = std
		_ = suffix
		stdstr := moxierun.Reslice(layout, int32(int32(len(prefix))), int32(int32(len(layout))-int32(len(suffix))))
		_ = stdstr
		vp, err = skipAt(value, vp, prefix)
		if err != nil {
			return Time{}, newParseError(alayout, avalue, prefix, moxierun.Reslice(value, int32(vp), int32(len(value))), moxierun.Lit(""))
		}
		if std == 0 {
			if vp != int32(len(value)) {
				return Time{}, newParseError(alayout, avalue, moxierun.Lit(""), moxierun.Reslice(value, int32(vp), int32(len(value))), moxierun.Concat(moxierun.Lit(": extra text: "), []byte(quote(moxierun.Reslice(value, int32(vp), int32(len(value)))))))
			}
			break
		}
		layout = suffix
		var p []byte
		_ = p
		hold := moxierun.Reslice(value, int32(vp), int32(len(value)))
		_ = hold
		switch std & stdMask {
		case stdYear:
			if int32(len(value))-vp < 2 {
				err = errBad
				break
			}
			p = moxierun.Reslice(value, int32(vp), int32(vp+2))
			vp += 2
			year, err = atoi(p)
			if err != nil {
				break
			}
			if year >= 69 {

				year += 1900
			} else {
				year += 2000
			}
		case stdLongYear:
			if int32(len(value))-vp < 4 || !isDigit(value, vp) {
				err = errBad
				break
			}
			p = moxierun.Reslice(value, int32(vp), int32(vp+4))
			vp += 4
			year, err = atoi(p)
		case stdMonth:
			smn := _shortMonthNames()
			month, vp, err = lookupAt(smn, value, vp)
			month++
		case stdLongMonth:
			lmn := _longMonthNames()
			month, vp, err = lookupAt(lmn, value, vp)
			month++
		case stdNumMonth, stdZeroMonth:
			month, vp, err = getnumAt(value, vp, std == stdZeroMonth)
			if err == nil && (month <= 0 || 12 < month) {
				rangeErrString = moxierun.Lit("month")
			}
		case stdWeekDay:
			sdn := _shortDayNames()
			_, vp, err = lookupAt(sdn, value, vp)
		case stdLongWeekDay:
			ldn := _longDayNames()
			_, vp, err = lookupAt(ldn, value, vp)
		case stdDay, stdUnderDay, stdZeroDay:
			if std == stdUnderDay && vp < int32(len(value)) && value[vp] == ' ' {
				vp++
			}
			day, vp, err = getnumAt(value, vp, std == stdZeroDay)

		case stdUnderYearDay, stdZeroYearDay:
			for i := int32(0); i < 2; i++ {
				if std == stdUnderYearDay && vp < int32(len(value)) && value[vp] == ' ' {
					vp++
				}
			}
			yday, vp, err = getnum3At(value, vp, std == stdZeroYearDay)

		case stdHour:
			hour, vp, err = getnumAt(value, vp, false)
			if hour < 0 || 24 <= hour {
				rangeErrString = moxierun.Lit("hour")
			}
		case stdHour12, stdZeroHour12:
			hour, vp, err = getnumAt(value, vp, std == stdZeroHour12)
			if hour < 0 || 12 < hour {
				rangeErrString = moxierun.Lit("hour")
			}
		case stdMinute, stdZeroMinute:
			minute, vp, err = getnumAt(value, vp, std == stdZeroMinute)
			if minute < 0 || 60 <= minute {
				rangeErrString = moxierun.Lit("minute")
			}
		case stdSecond, stdZeroSecond:
			sec, vp, err = getnumAt(value, vp, std == stdZeroSecond)
			if err != nil {
				break
			}
			if sec < 0 || 60 <= sec {
				rangeErrString = moxierun.Lit("second")
				break
			}

			if int32(len(value))-vp >= 2 && commaOrPeriod(value[vp]) && isDigit(value, vp+1) {
				_, std, _ = nextStdChunk(layout)
				std &= stdMask
				if std == stdFracSecond0 || std == stdFracSecond9 {

					break
				}
				var n int32 = 2
				_ = n
				for ; vp+n < int32(len(value)) && isDigit(value, vp+n); n++ {
				}
				nsec, rangeErrString, err = parseNanosecondsAt(value, vp, n)
				vp += n
			}
		case stdPM:
			if int32(len(value))-vp < 2 {
				err = errBad
				break
			}
			p = moxierun.Reslice(value, int32(vp), int32(vp+2))
			vp += 2
			switch {
			case moxierun.BytesEqual(p, moxierun.Lit("PM")):
				pmSet = true
			case moxierun.BytesEqual(p, moxierun.Lit("AM")):
				amSet = true
			default:
				err = errBad
			}
		case stdpm:
			if int32(len(value))-vp < 2 {
				err = errBad
				break
			}
			p = moxierun.Reslice(value, int32(vp), int32(vp+2))
			vp += 2
			switch {
			case moxierun.BytesEqual(p, moxierun.Lit("pm")):
				pmSet = true
			case moxierun.BytesEqual(p, moxierun.Lit("am")):
				amSet = true
			default:
				err = errBad
			}
		case stdISO8601TZ, stdISO8601ShortTZ, stdISO8601ColonTZ, stdISO8601SecondsTZ, stdISO8601ColonSecondsTZ, stdNumTZ, stdNumShortTZ, stdNumColonTZ, stdNumSecondsTz, stdNumColonSecondsTZ:

			if (std == stdISO8601TZ || std == stdISO8601ShortTZ || std == stdISO8601ColonTZ || std == stdISO8601SecondsTZ || std == stdISO8601ColonSecondsTZ) && int32(len(value))-vp >= 1 && value[vp] == 'Z' {
				vp++
				z = UTC()
				break
			}
			var sign, hb, mb, seconds []byte
			if std == stdISO8601ColonTZ || std == stdNumColonTZ {
				if int32(len(value))-vp < 6 {
					err = errBad
					break
				}
				if value[vp+3] != ':' {
					err = errBad
					break
				}
				sign, hb, mb, seconds = moxierun.Reslice(value, int32(vp), int32(vp+1)), moxierun.Reslice(value, int32(vp+1), int32(vp+3)), moxierun.Reslice(value, int32(vp+4), int32(vp+6)), moxierun.Lit("00")
				vp += 6
			} else if std == stdNumShortTZ || std == stdISO8601ShortTZ {
				if int32(len(value))-vp < 3 {
					err = errBad
					break
				}
				sign, hb, mb, seconds = moxierun.Reslice(value, int32(vp), int32(vp+1)), moxierun.Reslice(value, int32(vp+1), int32(vp+3)), moxierun.Lit("00"), moxierun.Lit("00")
				vp += 3
			} else if std == stdISO8601ColonSecondsTZ || std == stdNumColonSecondsTZ {
				if int32(len(value))-vp < 9 {
					err = errBad
					break
				}
				if value[vp+3] != ':' || value[vp+6] != ':' {
					err = errBad
					break
				}
				sign, hb, mb, seconds = moxierun.Reslice(value, int32(vp), int32(vp+1)), moxierun.Reslice(value, int32(vp+1), int32(vp+3)), moxierun.Reslice(value, int32(vp+4), int32(vp+6)), moxierun.Reslice(value, int32(vp+7), int32(vp+9))
				vp += 9
			} else if std == stdISO8601SecondsTZ || std == stdNumSecondsTz {
				if int32(len(value))-vp < 7 {
					err = errBad
					break
				}
				sign, hb, mb, seconds = moxierun.Reslice(value, int32(vp), int32(vp+1)), moxierun.Reslice(value, int32(vp+1), int32(vp+3)), moxierun.Reslice(value, int32(vp+3), int32(vp+5)), moxierun.Reslice(value, int32(vp+5), int32(vp+7))
				vp += 7
			} else {
				if int32(len(value))-vp < 5 {
					err = errBad
					break
				}
				sign, hb, mb, seconds = moxierun.Reslice(value, int32(vp), int32(vp+1)), moxierun.Reslice(value, int32(vp+1), int32(vp+3)), moxierun.Reslice(value, int32(vp+3), int32(vp+5)), moxierun.Lit("00")
				vp += 5
			}
			var hr, mm, ss int32
			hr, _, err = getnum(hb, true)
			if err == nil {
				mm, _, err = getnum(mb, true)
				if err == nil {
					ss, _, err = getnum(seconds, true)
				}
			}

			if hr > 24 {
				rangeErrString = moxierun.Lit("time zone offset hour")
			}
			if mm > 60 {
				rangeErrString = moxierun.Lit("time zone offset minute")
			}
			if ss > 60 {
				rangeErrString = moxierun.Lit("time zone offset second")
			}
			zoneOffset = (hr*60+mm)*60 + ss
			switch sign[0] {
			case '+':
			case '-':
				zoneOffset = -zoneOffset
			default:
				err = errBad
			}
		case stdTZ:

			if int32(len(value))-vp >= 3 && moxierun.BytesEqual(moxierun.Reslice(value, int32(vp), int32(vp+3)), moxierun.Lit("UTC")) {
				z = UTC()
				vp += 3
				break
			}
			n, ok := parseTimeZoneAt(value, vp)
			if !ok {
				err = errBad
				break
			}
			zoneName = moxierun.Reslice(value, int32(vp), int32(vp+n))
			vp += n
		case stdFracSecond0:

			ndigit := 1 + digitsLen(std)
			if int32(len(value))-vp < ndigit {
				err = errBad
				break
			}
			nsec, rangeErrString, err = parseNanosecondsAt(value, vp, ndigit)
			vp += ndigit
		case stdFracSecond9:
			if int32(len(value))-vp < 2 || !commaOrPeriod(value[vp]) || value[vp+1] < '0' || '9' < value[vp+1] {

				break
			}
			var i int32 = 0
			for vp+i+1 < int32(len(value)) && '0' <= value[vp+i+1] && value[vp+i+1] <= '9' {
				i++
			}
			nsec, rangeErrString, err = parseNanosecondsAt(value, vp, 1+i)
			vp += 1 + i
		}
		if int32(len(rangeErrString)) != 0 {
			return Time{}, newParseError(alayout, avalue, stdstr, moxierun.Reslice(value, int32(vp), int32(len(value))), moxierun.ConcatN([][]byte{moxierun.Lit(": "), []byte(rangeErrString), moxierun.Lit(" out of range")}))
		}
		if err != nil {
			return Time{}, newParseError(alayout, avalue, stdstr, hold, moxierun.Lit(""))
		}
	}
	if pmSet && hour < 12 {
		hour += 12
	} else if amSet && hour == 12 {
		hour = 0
	}

	if yday >= 0 {
		var d int32
		_ = d
		var m int32
		_ = m
		if isLeap(year) {
			if yday == 31+29 {
				m = int32(February)
				d = 29
			} else if yday > 31+29 {
				yday--
			}
		}
		if yday < 1 || yday > 365 {
			return Time{}, newParseError(alayout, avalue, moxierun.Lit(""), value, moxierun.Lit(": day-of-year out of range"))
		}
		if m == 0 {
			m = (yday-1)/31 + 1
			if daysBefore(Month(m+1)) < yday {
				m++
			}
			d = yday - daysBefore(Month(m))
		}

		if month >= 0 && month != m {
			return Time{}, newParseError(alayout, avalue, moxierun.Lit(""), value, moxierun.Lit(": day-of-year does not match month"))
		}
		month = m
		if day >= 0 && day != d {
			return Time{}, newParseError(alayout, avalue, moxierun.Lit(""), value, moxierun.Lit(": day-of-year does not match day"))
		}
		day = d
	} else {
		if month < 0 {
			month = int32(January)
		}
		if day < 0 {
			day = 1
		}
	}

	if day < 1 || day > daysIn(Month(month), year) {
		return Time{}, newParseError(alayout, avalue, moxierun.Lit(""), value, moxierun.Lit(": day out of range"))
	}
	if z != nil {
		return Date(year, Month(month), day, hour, minute, sec, nsec, z), nil
	}
	if zoneOffset != -1 {
		t := Date(year, Month(month), day, hour, minute, sec, nsec, UTC())
		_ = t
		t.addSec(-int64(zoneOffset))

		name, offset, _, _, _ := local.lookup(t.unixSec())
		_ = name
		_ = offset
		if offset == zoneOffset && (int32(len(zoneName)) == 0 || moxierun.BytesEqual(name, zoneName)) {
			t.setLoc(local)
			return t, nil
		}

		zoneNameCopy := stringslite.Clone(zoneName)
		_ = zoneNameCopy
		t.setLoc(FixedZone(zoneNameCopy, zoneOffset))
		return t, nil
	}
	if int32(len(zoneName)) != 0 {
		t := Date(year, Month(month), day, hour, minute, sec, nsec, UTC())
		_ = t

		offset, ok := local.lookupName(zoneName, t.unixSec())
		_ = offset
		_ = ok
		if ok {
			t.addSec(-int64(offset))
			t.setLoc(local)
			return t, nil
		}

		if int32(len(zoneName)) > 3 && moxierun.BytesEqual(moxierun.Reslice(zoneName, int32(0), int32(3)), moxierun.Lit("GMT")) {
			offset, _ = atoi(moxierun.Reslice(zoneName, int32(3), int32(len(zoneName))))
			offset *= 3600
		}
		zoneNameCopy := stringslite.Clone(zoneName)
		_ = zoneNameCopy
		t.setLoc(FixedZone(zoneNameCopy, offset))
		return t, nil
	}

	return Date(year, Month(month), day, hour, minute, sec, nsec, defaultLocation), nil
}

func parseTimeZone(value []byte) (length int32, ok bool) {
	return parseTimeZoneAt(value, 0)
}

func parseTimeZoneAt(value []byte, vp int32) (length int32, ok bool) {
	if int32(len(value))-vp < 3 {
		return 0, false
	}

	if int32(len(value))-vp >= 4 && (moxierun.BytesEqual(moxierun.Reslice(value, int32(vp), int32(vp+4)), moxierun.Lit("ChST")) || moxierun.BytesEqual(moxierun.Reslice(value, int32(vp), int32(vp+4)), moxierun.Lit("MeST"))) {
		return 4, true
	}

	if moxierun.BytesEqual(moxierun.Reslice(value, int32(vp), int32(vp+3)), moxierun.Lit("GMT")) {
		length = parseGMTAt(value, vp)
		return length, true
	}

	if value[vp] == '+' || value[vp] == '-' {
		length = parseSignedOffsetAt(value, vp)
		ok = length > 0
		return length, ok
	}

	var nUpper int32
	_ = nUpper
	for nUpper = 0; nUpper < 6; nUpper++ {
		if vp+nUpper >= int32(len(value)) {
			break
		}
		if c := value[vp+nUpper]; c < 'A' || 'Z' < c {
			break
		}
	}
	switch nUpper {
	case 0, 1, 2, 6:
		return 0, false
	case 5:
		if value[4] == 'T' {
			return 5, true
		}
	case 4:

		if value[3] == 'T' || moxierun.BytesEqual(moxierun.Reslice(value, int32(0), int32(4)), moxierun.Lit("WITA")) {
			return 4, true
		}
	case 3:
		return 3, true
	}
	return 0, false
}

func parseGMT(value []byte) (rn int32) { return parseGMTAt(value, 0) }

func parseGMTAt(value []byte, vp int32) (rn int32) {
	vp += 3
	if vp == int32(len(value)) {
		return 3
	}
	return 3 + parseSignedOffsetAt(value, vp)
}

func parseSignedOffset(value []byte) (rn int32) {
	return parseSignedOffsetAt(value, 0)
}

func parseSignedOffsetAt(value []byte, vp int32) (rn int32) {
	sign := value[vp]
	_ = sign
	if sign != '-' && sign != '+' {
		return 0
	}
	x, rem, err := leadingInt(moxierun.Reslice(value, int32(vp+1), int32(len(value))))
	_ = x
	_ = rem
	_ = err

	if err != nil || int32(len(rem)) == int32(len(value))-(vp+1) {
		return 0
	}
	if x > 23 {
		return 0
	}
	return int32(len(value)) - int32(len(rem))
}

func commaOrPeriod(b byte) (rok bool) { return b == '.' || b == ',' }

func parseNanoseconds(value []byte, nbytes int32) (ns int32, rangeErrString []byte, err error) {
	return parseNanosecondsAt(value, 0, nbytes)
}

func parseNanosecondsAt(value []byte, vp int32, nbytes int32) (ns int32, rangeErrString []byte, err error) {
	if !commaOrPeriod(value[vp]) {
		err = errBad
		return ns, rangeErrString, err
	}
	if nbytes > 10 {
		nbytes = 10
	}
	if ns, err = atoi(moxierun.Reslice(value, int32(vp+1), int32(vp+nbytes))); err != nil {
		return ns, rangeErrString, err
	}
	if ns < 0 {
		rangeErrString = moxierun.Lit("fractional second")
		return ns, rangeErrString, err
	}

	scaleDigits := 10 - nbytes
	_ = scaleDigits
	for i := int32(0); i < scaleDigits; i++ {
		ns *= 10
	}
	return ns, rangeErrString, err
}

var errLeadingInt error

func leadingInt(s []byte) (x uint64, rem []byte, err error) {
	var i int32 = 0
	_ = i
	for ; i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if c < '0' || c > '9' {
			break
		}
		if x > 1<<63/10 {

			return 0, []byte(rem), errLeadingInt
		}
		x = x*10 + uint64(c) - '0'
		if x > 1<<63 {

			return 0, []byte(rem), errLeadingInt
		}
	}
	return x, []byte(moxierun.Reslice(s, int32(i), int32(len(s)))), nil
}

func leadingFraction(s []byte) (x uint64, scale float64, rem []byte) {
	var i int32 = 0
	_ = i
	scale = 1
	overflow := false
	_ = overflow
	for ; i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if c < '0' || c > '9' {
			break
		}
		if overflow {
			continue
		}
		if x > (1<<63-1)/10 {

			overflow = true
			continue
		}
		y := x*10 + uint64(c) - '0'
		_ = y
		if y > 1<<63 {
			overflow = true
			continue
		}
		x = y
		scale *= 10
	}
	return x, scale, []byte(moxierun.Reslice(s, int32(i), int32(len(s))))
}

func _unitMap() (rm map[string]uint64) {
	return map[string]uint64{"ns": uint64(Nanosecond), "us": uint64(Microsecond), "µs": uint64(Microsecond), "μs": uint64(Microsecond), "ms": uint64(Millisecond), "s": uint64(Second), "m": uint64(Minute), "h": uint64(Hour)}

}

func ParseDuration(s []byte) (rduration Duration, rerr error) {

	orig := s
	_ = orig
	var d uint64
	_ = d
	neg := false
	_ = neg

	if int32(len(s)) != 0 {
		c := s[0]
		_ = c
		if c == '-' || c == '+' {
			neg = c == '-'
			s = moxierun.Reslice(s, int32(1), int32(len(s)))
		}
	}

	if moxierun.BytesEqual(s, moxierun.Lit("0")) {
		return 0, nil
	}
	if int32(len(s)) == 0 {
		return 0, errors.New(moxierun.Concat(moxierun.Lit("time: invalid duration "), []byte(quote(orig))))
	}
	for int32(len(s)) != 0 {
		var (
			v, f  uint64
			scale float64 = 1
		)
		_ = v
		_ = f
		_ = scale

		var err error
		_ = err

		if !(s[0] == '.' || '0' <= s[0] && s[0] <= '9') {
			return 0, errors.New(moxierun.Concat(moxierun.Lit("time: invalid duration "), []byte(quote(orig))))
		}
		var pl int32 = int32(len(s))
		_ = pl
		v, s, err = leadingInt(s)
		if err != nil {
			return 0, errors.New(moxierun.Concat(moxierun.Lit("time: invalid duration "), []byte(quote(orig))))
		}
		pre := pl != int32(len(s))
		_ = pre

		post := false
		_ = post
		if int32(len(s)) != 0 && s[0] == '.' {
			s = moxierun.Reslice(s, int32(1), int32(len(s)))
			var pl2 int32 = int32(len(s))
			_ = pl2
			f, scale, s = leadingFraction(s)
			post = pl2 != int32(len(s))
		}
		if !pre && !post {

			return 0, errors.New(moxierun.Concat(moxierun.Lit("time: invalid duration "), []byte(quote(orig))))
		}
		var i int32 = 0
		_ = i
		for ; i < int32(len(s)); i++ {
			c := s[i]
			_ = c
			if c == '.' || '0' <= c && c <= '9' {
				break
			}
		}
		if i == 0 {
			return 0, errors.New(moxierun.Concat(moxierun.Lit("time: missing unit in duration "), []byte(quote(orig))))
		}
		u := moxierun.Reslice(s, int32(0), int32(i))
		_ = u
		s = moxierun.Reslice(s, int32(i), int32(len(s)))
		um := _unitMap()
		_ = um
		unit, ok := um[string(u)]
		_ = unit
		_ = ok
		if !ok {
			return 0, errors.New(moxierun.ConcatN([][]byte{moxierun.Lit("time: unknown unit "), []byte(quote(u)), moxierun.Lit(" in duration "), []byte(quote(orig))}))
		}
		if v > 1<<63/unit {

			return 0, errors.New(moxierun.Concat(moxierun.Lit("time: invalid duration "), []byte(quote(orig))))
		}
		v *= unit
		if f > 0 {

			v += uint64(float64(f) * (float64(unit) / scale))
			if v > 1<<63 {

				return 0, errors.New(moxierun.Concat(moxierun.Lit("time: invalid duration "), []byte(quote(orig))))
			}
		}
		d += v
		if d > 1<<63 {
			return 0, errors.New(moxierun.Concat(moxierun.Lit("time: invalid duration "), []byte(quote(orig))))
		}
	}
	if neg {
		return -Duration(d), nil
	}
	if d > 1<<63-1 {
		return 0, errors.New(moxierun.Concat(moxierun.Lit("time: invalid duration "), []byte(quote(orig))))
	}
	return Duration(d), nil
}

func init() {
	errLocation = errors.New(moxierun.Lit("time: invalid location name"))
	errBadData = errors.New(moxierun.Lit("malformed time zone information"))
	errAtoi = errors.New(moxierun.Lit("time: invalid number"))
	errBad = errors.New(moxierun.Lit("bad value for field"))
	errLeadingInt = errors.New(moxierun.Lit("time: bad [0-9]*"))
}
