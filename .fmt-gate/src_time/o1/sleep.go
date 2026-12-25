package time

import (
	"moxieout/moxierun"
	"unsafe"
)

func Sleep(d Duration) { moxierun.Fatal(moxierun.Lit("mxtogo: linkname Sleep is not implemented")) }

func syncTimer(c chan Time) (rpointer unsafe.Pointer) {
	return *(*unsafe.Pointer)(unsafe.Pointer(&c))
}

func when(d Duration) (rn int64) {
	if d <= 0 {
		return runtimeNano()
	}
	t := runtimeNano() + int64(d)
	_ = t
	if t < 0 {

		t = 1<<63 - 1
	}
	return t
}

func newTimer(whenNs int64, period int64, f func(unsafe.Pointer, uintptr, int64), arg unsafe.Pointer, cp unsafe.Pointer) (rtimer *Timer) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname newTimer is not implemented"))
	panic("moxie: unreachable")
}

func stopTimer(*Timer) (rok bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname stopTimer is not implemented"))
	panic("moxie: unreachable")
}

func resetTimer(t *Timer, whenNs int64, period int64) (rok bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname resetTimer is not implemented"))
	panic("moxie: unreachable")
}

type Timer struct {
	C         <-chan Time
	initTimer bool
}

func (t *Timer) Stop() (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Timer).Stop called on nil"))
	}
	if !t.initTimer {
		moxierun.Fatal(moxierun.Lit("time: Stop called on uninitialized Timer"))
	}
	return stopTimer(t)
}

func NewTimer(d Duration) (rtimer *Timer) {
	c := make(chan Time, 1)
	_ = c
	t := (*Timer)(newTimer(when(d), 0, sendTime, syncTimer(c), syncTimer(c)))
	_ = t
	t.C = c
	return t
}

func (t *Timer) Reset(d Duration) (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Timer).Reset called on nil"))
	}
	if !t.initTimer {
		moxierun.Fatal(moxierun.Lit("time: Reset called on uninitialized Timer"))
	}
	w := when(d)
	_ = w
	return resetTimer(t, w, 0)
}

func sendTime(c unsafe.Pointer, seq uintptr, delta int64) {
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case (*(*chan Time)(unsafe.Pointer(&c))) <- func() Time {
				__moxie_recv := Now()
				_ = __moxie_recv
				return __moxie_recv.Add(Duration(-delta))
			}():
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
				}
			}
		}
	}

}

func After(d Duration) (rtime <-chan Time) { return NewTimer(d).C }

func AfterFunc(d Duration, f func()) (rtimer *Timer) {

	box := []func(){f}
	_ = box
	return (*Timer)(newTimer(when(d), 0, goFunc, unsafe.Pointer(&box[0]), nil))
}

func goFunc(arg unsafe.Pointer, seq uintptr, delta int64) {
	(*(*func())(arg))()
}

type TimerSink interface {
	OnTimer(kind int32)
}

func AfterFuncOwner(d Duration, owner TimerSink, kind int32) (rtimer *Timer) {
	box := []timerSinkBox{{owner: owner, kind: kind}}
	_ = box
	return (*Timer)(newTimer(when(d), 0, goTimerSink, unsafe.Pointer(&box[0]), nil))
}

func goTimerSink(arg unsafe.Pointer, seq uintptr, delta int64) {
	b := (*timerSinkBox)(arg)
	_ = b
	b.owner.OnTimer(b.kind)
}

type timerSinkBox struct {
	owner TimerSink
	kind  int32
}

//mxtogo:generated stringer
func (v Timer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v timerSinkBox) String() string {
	return string(moxierun.Render(v))
}
