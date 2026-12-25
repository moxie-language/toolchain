package time

import (
	"moxieout/moxierun"
	"unsafe"
)

type Ticker struct {
	C          <-chan Time
	initTicker bool
}

func NewTicker(d Duration) (rticker *Ticker) {
	if d <= 0 {
		moxierun.Fatal(moxierun.Lit("non-positive interval for NewTicker"))
	}

	c := make(chan Time, 1)
	_ = c
	t := (*Ticker)(unsafe.Pointer(newTimer(when(d), int64(d), sendTime, syncTimer(c), syncTimer(c))))
	_ = t
	t.C = c
	return t
}

func (t *Ticker) Stop() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Ticker).Stop called on nil"))
	}
	if !t.initTicker {

		return
	}
	stopTimer((*Timer)(unsafe.Pointer(t)))
}

func (t *Ticker) Reset(d Duration) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: time.(*Ticker).Reset called on nil"))
	}
	if d <= 0 {
		moxierun.Fatal(moxierun.Lit("non-positive interval for Ticker.Reset"))
	}
	if !t.initTicker {
		moxierun.Fatal(moxierun.Lit("time: Reset called on uninitialized Ticker"))
	}
	resetTimer((*Timer)(unsafe.Pointer(t)), when(d), int64(d))
}

func Tick(d Duration) (rtime <-chan Time) {
	if d <= 0 {
		return nil
	}
	return NewTicker(d).C
}

//mxtogo:generated stringer
func (v Ticker) String() string {
	return string(moxierun.Render(v))
}
