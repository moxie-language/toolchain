package breaker

import (
	"moxieout/moxierun"
	"moxieout/time"
)

func Closed(done chan struct {
}) (closed bool) {
	if done == nil {
		return false
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-done:
				return true
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{

					return false
				}
			}
		}
	}
	panic("moxie: unreachable")

}

type Deadline struct {
	at   time.Time
	done chan struct {
	}
}

func After(d time.Duration) (done chan struct {
}, dl *Deadline) {
	done = make(chan struct {
	}, 1)
	dl = &Deadline{func() time.Time {
		__moxie_recv := time.Now()
		_ = __moxie_recv
		return __moxie_recv.Add(d)
	}(), done}
	return done, dl
}

func (dl *Deadline) Fire(now time.Time) (fired bool) {
	if dl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: breaker.(*Deadline).Fire called on nil"))
	}
	if dl == nil || dl.done == nil || Closed(dl.done) {
		return false
	}
	if now.Before(dl.at) {
		return false
	}
	close(dl.done)
	return true
}

func (g *Group) Add(done chan struct {
}) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: breaker.(*Group).Add called on nil"))
	}
	g.breakers = moxierun.Push(g.breakers, done)
}

func (g *Group) Close() {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: breaker.(*Group).Close called on nil"))
	}
	for _, b := range g.breakers {
		_ = b
		if b != nil && !Closed(b) {
			close(b)
		}
	}
	g.breakers = moxierun.Resize(g.breakers, 0)
}

type Group struct {
	breakers []chan struct {
	}
}

//mxtogo:generated stringer
func (v Deadline) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Group) String() string {
	return string(moxierun.Render(v))
}
