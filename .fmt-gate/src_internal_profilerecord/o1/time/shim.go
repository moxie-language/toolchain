// Package time is the Moxie time surface: layout strings are text.
package time

import (
	"strconv"
	gotime "time"
)

type Time struct{ gotime.Time }

type Duration = gotime.Duration

const (
	Nanosecond  = gotime.Nanosecond
	Microsecond = gotime.Microsecond
	Millisecond = gotime.Millisecond
	Second      = gotime.Second
	Minute      = gotime.Minute
	Hour        = gotime.Hour
)

var (
	ANSIC       = []byte(gotime.ANSIC)
	UnixDate    = []byte(gotime.UnixDate)
	RubyDate    = []byte(gotime.RubyDate)
	RFC822      = []byte(gotime.RFC822)
	RFC822Z     = []byte(gotime.RFC822Z)
	RFC850      = []byte(gotime.RFC850)
	RFC1123     = []byte(gotime.RFC1123)
	RFC1123Z    = []byte(gotime.RFC1123Z)
	RFC3339     = []byte(gotime.RFC3339)
	RFC3339Nano = []byte(gotime.RFC3339Nano)
	Kitchen     = []byte(gotime.Kitchen)
	Stamp       = []byte(gotime.Stamp)
	StampMilli  = []byte(gotime.StampMilli)
	StampMicro  = []byte(gotime.StampMicro)
	StampNano   = []byte(gotime.StampNano)
	DateTime    = []byte(gotime.DateTime)
	DateOnly    = []byte(gotime.DateOnly)
	TimeOnly    = []byte(gotime.TimeOnly)
	Layout      = []byte(gotime.Layout)
)

func Now() (t Time)                 { t.Time = gotime.Now(); return }
func Since(t Time) Duration         { return gotime.Since(t.Time) }
func Sleep(d Duration)              { gotime.Sleep(d) }
func Unix(sec, nsec int64) (t Time) { t.Time = gotime.Unix(sec, nsec); return }

func (t *Time) After(u Time) bool   { return t.Time.After(u.Time) }
func (t *Time) Before(u Time) bool  { return t.Time.Before(u.Time) }
func (t *Time) Equal(u Time) bool   { return t.Time.Equal(u.Time) }
func (t *Time) Sub(u Time) Duration { return t.Time.Sub(u.Time) }
func (t *Time) Add(d Duration) Time { return Time{t.Time.Add(d)} }

func (t *Time) Format(layout []byte) []byte {
	return []byte(t.Time.Format(string(layout)))
}

func Parse(layout, value []byte) (t Time, err error) {
	gt, err := gotime.Parse(string(layout), string(value))
	t.Time = gt
	return
}

func ParseDuration(s []byte) (d Duration, err error) {
	return gotime.ParseDuration(string(s))
}

func DurationOf(n int64) Duration { return Duration(n) }

type Timer struct {
	C <-chan Time
	t *gotime.Timer
}

func AfterFunc(d Duration, f func()) *Timer { return &Timer{t: gotime.AfterFunc(d, f)} }

// NewTimer fires once after d and delivers on C, as the Moxie Timer does.
func NewTimer(d Duration) *Timer {
	gt := gotime.NewTimer(d)
	c := make(chan Time, 1)
	go func() {
		v := <-gt.C
		c <- Time{v}
	}()
	return &Timer{C: c, t: gt}
}

// After waits for the duration to elapse and then sends the current time on the
// returned channel, as Moxie's time.After does.
func After(d Duration) (c <-chan Time) {
	ch := make(chan Time, 1)
	gt := gotime.NewTimer(d)
	go func() { ch <- Time{<-gt.C} }()
	return ch
}

// Ticker delivers a clock tick every d.
type Ticker struct {
	C <-chan Time
	t *gotime.Ticker
}

func NewTicker(d Duration) *Ticker {
	gt := gotime.NewTicker(d)
	c := make(chan Time, 1)
	go func() {
		for v := range gt.C {
			select {
			case c <- Time{v}:
			default:
			}
		}
	}()
	return &Ticker{C: c, t: gt}
}

func (t *Ticker) Stop()                { t.t.Stop() }
func (t *Ticker) Reset(d Duration)     { t.t.Reset(d) }

func (t *Timer) Stop() bool { return t.t.Stop() }

func (t *Timer) Reset(d Duration) bool { return t.t.Reset(d) }

func Until(t Time) Duration { return gotime.Until(t.Time) }

func (t *Time) AddDate(years, months, days int32) Time {
	return Time{t.Time.AddDate(int(years), int(months), int(days))}
}

func (t *Time) UTC() Time                { return Time{t.Time.UTC()} }
func (t *Time) Local() Time              { return Time{t.Time.Local()} }
func (t *Time) Round(d Duration) Time    { return Time{t.Time.Round(d)} }
func (t *Time) Truncate(d Duration) Time { return Time{t.Time.Truncate(d)} }

func (t *Time) Year() int32       { return int32(t.Time.Year()) }
func (t *Time) Month() int32      { return int32(t.Time.Month()) }
func (t *Time) Day() int32        { return int32(t.Time.Day()) }
func (t *Time) Hour() int32       { return int32(t.Time.Hour()) }
func (t *Time) Minute() int32     { return int32(t.Time.Minute()) }
func (t *Time) Second() int32     { return int32(t.Time.Second()) }
func (t *Time) Nanosecond() int32 { return int32(t.Time.Nanosecond()) }
func (t *Time) Weekday() int32    { return int32(t.Time.Weekday()) }
func (t *Time) YearDay() int32    { return int32(t.Time.YearDay()) }
func (t *Time) Unix() int64       { return t.Time.Unix() }
func (t *Time) UnixMilli() int64  { return t.Time.UnixMilli() }
func (t *Time) UnixMicro() int64  { return t.Time.UnixMicro() }
func (t *Time) UnixNano() int64   { return t.Time.UnixNano() }

func (t *Time) Date() (year, month, day int32) {
	y, m, d := t.Time.Date()
	return int32(y), int32(m), int32(d)
}

func (t *Time) Clock() (hour, min, sec int32) {
	h, m, s := t.Time.Clock()
	return int32(h), int32(m), int32(s)
}

func (t *Time) ISOWeek() (year, week int32) {
	y, w := t.Time.ISOWeek()
	return int32(y), int32(w)
}

// ParseError is returned by Parse for a malformed input.
type ParseError struct {
	Layout     []byte
	Value      []byte
	LayoutElem []byte
	ValueElem  []byte
	Message    []byte
}

func (e *ParseError) Error() string {
	if len(e.Message) == 0 {
		return "parsing time " + strconv.Quote(string(e.Value)) + " as " +
			strconv.Quote(string(e.Layout)) + ": cannot parse " +
			strconv.Quote(string(e.ValueElem)) + " as " + strconv.Quote(string(e.LayoutElem))
	}
	return "parsing time " + strconv.Quote(string(e.Value)) + string(e.Message)
}

func (e *ParseError) String() []byte { return []byte(e.Error()) }

// TimerSink receives timer expiries through its owner rather than a closure;
// the owner is boxed by the source so no frame is captured.
type TimerSink interface {
	OnTimer(kind int32)
}

func AfterFuncOwner(d Duration, owner TimerSink, kind int32) *Timer {
	return &Timer{t: gotime.AfterFunc(d, func() { owner.OnTimer(kind) })}
}

type Location = gotime.Location

func (t Time) Location() *Location { return t.Time.Location() }

func LoadLocation(name []byte) (*Location, error) { return gotime.LoadLocation(string(name)) }

func FixedZone(name []byte, offset int32) *Location {
	return gotime.FixedZone(string(name), int(offset))
}

type Month = gotime.Month

var January = gotime.January

func Date(year int32, month Month, day, hour, minute, sec, nsec int32, loc *Location) (t Time) {
	return Time{gotime.Date(int(year), month, int(day), int(hour), int(minute), int(sec), int(nsec), loc)}
}

func UTC() *Location { return gotime.UTC }

func Local() *Location { return gotime.Local }

func (t Time) In(loc *Location) Time { return Time{t.Time.In(loc)} }

func (t Time) Zone() (name []byte, offset int32) {
	n, o := t.Time.Zone()
	return []byte(n), int32(o)
}

func (t Time) AppendFormat(b []byte, layout []byte) []byte {
	return t.Time.AppendFormat(b, string(layout))
}

func (t Time) Compare(u Time) int32 { return int32(t.Time.Compare(u.Time)) }
func (t Time) IsZero() bool         { return t.Time.IsZero() }
func (t Time) IsDST() bool          { return t.Time.IsDST() }
func (t Time) String() string       { return t.Time.String() }
