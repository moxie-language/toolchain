package context

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/time"
)

type Context interface {
	Deadline() (deadline time.Time, ok bool)
	Done() <-chan struct {
	}
	Err() error
}

var Canceled error

var deadlineExceeded error

func DeadlineExceeded() (err error) { return deadlineExceeded }

type deadlineExceededError struct {
}

func (e deadlineExceededError) Error() (msg string) {
	return string(moxierun.Lit("context deadline exceeded"))
}

func (e deadlineExceededError) String() (msg string) { return string(e.Error()) }

func (e deadlineExceededError) Timeout() (ok bool) { return true }

func (e deadlineExceededError) Temporary() (ok bool) { return true }

type emptyCtx struct {
}

func (e emptyCtx) Deadline() (deadline time.Time, ok bool) { return deadline, ok }

func (e emptyCtx) Done() (d <-chan struct {
}) {
	return nil
}

func (e emptyCtx) Err() (err error) { return nil }

var background Context

func init() {
	deadlineExceeded = &deadlineExceededError{}
	background = &emptyCtx{}
	Canceled = errors.New(moxierun.Lit("context canceled"))
	deadlines = &deadlineScheduler{}
}

func Background() (ctx Context) { return background }

type breakerCtx struct {
	done chan struct {
	}
	err         error
	cause       error
	deadline    time.Time
	hasDeadline bool
	parent      *breakerCtx
	children    map[*breakerCtx]struct {
	}
	afterFuncs []*afterFunc
}

func (c *breakerCtx) Deadline() (deadline time.Time, ok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*breakerCtx).Deadline called on nil"))
	}
	return c.deadline, c.hasDeadline
}

func (c *breakerCtx) Done() (d <-chan struct {
}) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*breakerCtx).Done called on nil"))
	}
	if c.done == nil {
		c.done = make(chan struct {
		}, 1)
	}
	return c.done
}

func (c *breakerCtx) Err() (err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*breakerCtx).Err called on nil"))
	}
	return c.err
}

type CancelFunc struct {
	c *breakerCtx
}

func (f *CancelFunc) Cancel() {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*CancelFunc).Cancel called on nil"))
	}
	if f.c == nil {
		return
	}
	deadlines.remove(f.c)
	f.c.cancel(true, Canceled, nil)
}

type CancelCauseFunc struct {
	c *breakerCtx
}

func (f *CancelCauseFunc) Cancel(cause error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*CancelCauseFunc).Cancel called on nil"))
	}
	if f.c == nil {
		return
	}
	deadlines.remove(f.c)
	f.c.cancel(true, Canceled, cause)
}

type deadlineEntry struct {
	c    *breakerCtx
	when time.Time
}

type deadlineScheduler struct {
	entries []*deadlineEntry
	timer   *time.Timer
}

var deadlines *deadlineScheduler

func (s *deadlineScheduler) add(c *breakerCtx, when time.Time) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*deadlineScheduler).add called on nil"))
	}
	s.entries = moxierun.Push(s.entries, &deadlineEntry{c: c, when: when})
	s.arm()
}

func (s *deadlineScheduler) remove(c *breakerCtx) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*deadlineScheduler).remove called on nil"))
	}
	n := int32(0)
	_ = n
	for _, e := range s.entries {
		_ = e
		if e.c != c {
			n++
		}
	}
	if n == int32(int32(len(s.entries))) {
		return
	}
	keep := make([]*deadlineEntry, n)
	_ = keep
	i := int32(0)
	_ = i
	for _, e := range s.entries {
		_ = e
		if e.c != c {
			keep[i] = e
			i++
		}
	}
	s.entries = moxierun.Reslice(keep, int32(0), int32(i))
	s.arm()
}

func (s *deadlineScheduler) arm() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*deadlineScheduler).arm called on nil"))
	}
	if int32(len(s.entries)) == 0 {
		return
	}
	earliest := s.entries[0]
	_ = earliest
	for _, e := range s.entries {
		_ = e
		if e.when.Before(earliest.when) {
			earliest = e
		}
	}
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	dur := time.Until(earliest.when)
	_ = dur
	if dur <= 0 {
		s.fire()
		return
	}
	s.timer = time.AfterFunc(dur, deadlineFired)
}

func (s *deadlineScheduler) fire() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*deadlineScheduler).fire called on nil"))
	}
	now := time.Now()
	_ = now
	snap := s.entries
	_ = snap
	keep := make([]*deadlineEntry, int32(len(snap)))
	_ = keep
	n := int32(0)
	_ = n
	for _, e := range snap {
		_ = e
		if e.when.After(now) {
			keep[n] = e
			n++
		} else {
			e.c.cancel(true, DeadlineExceeded(), nil)
		}
	}
	s.entries = moxierun.Reslice(keep, int32(0), int32(n))
	s.arm()
}

func deadlineFired() { deadlines.fire() }

func (c *breakerCtx) cancel(removeFromParent bool, err error, cause error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*breakerCtx).cancel called on nil"))
	}
	if c.err != nil {
		return
	}
	c.err = err
	if cause == nil {
		c.cause = err
	} else {
		c.cause = cause
	}
	if c.done == nil {
		c.done = make(chan struct {
		}, 1)
	}
	close(c.done)
	for _, child := range moxierun.SortedKeys(c.children) {
		_ = child
		child.cancel(false, err, cause)
	}
	c.children = nil
	for _, a := range c.afterFuncs {
		_ = a
		if a != nil && !a.done {
			a.done = true
			a.f.Call()
		}
	}
	c.afterFuncs = nil
	if removeFromParent && c.parent != nil {
		delete(c.parent.children, c)
	}
}

func newChild(parent Context) (child *breakerCtx) {
	if parent == nil {
		moxierun.Fatal(moxierun.Lit("cannot create context from nil parent"))
	}
	child = &breakerCtx{}
	if p, ok := parent.(*breakerCtx); ok {
		child.parent = p
		if p.err != nil {
			child.cancel(false, p.err, p.cause)
		} else {
			if p.children == nil {
				p.children = map[*breakerCtx]struct {
				}{}
			}
			p.children[child] = struct {
			}{}
		}
		return child
	}

	if d := parent.Done(); d != nil {
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-d:
					child.cancel(false, parent.Err(), parent.Err())
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						moxierun.Fatal(moxierun.Lit("context: parent does not support cancellation propagation"))
					}
				}
			}
		}

	}
	return child
}

func WithCancel(parent Context) (ctx Context, cancel CancelFunc) {
	c := newChild(parent)
	_ = c
	return c, CancelFunc{c: c}
}

func WithCancelCause(parent Context) (ctx Context, cancel CancelCauseFunc) {
	c := newChild(parent)
	_ = c
	return c, CancelCauseFunc{c: c}
}

func Cause(c Context) (err error) {
	if b, ok := c.(*breakerCtx); ok {
		return b.cause
	}
	return c.Err()
}

func WithoutCancel(parent Context) (ctx Context) {
	if parent == nil {
		moxierun.Fatal(moxierun.Lit("cannot create context from nil parent"))
	}
	return &withoutCancelCtx{parent}
}

type withoutCancelCtx struct {
	c Context
}

func (w *withoutCancelCtx) Deadline() (deadline time.Time, ok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*withoutCancelCtx).Deadline called on nil"))
	}
	return deadline, ok
}

func (w *withoutCancelCtx) Done() (d <-chan struct {
}) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*withoutCancelCtx).Done called on nil"))
	}
	return nil
}

func (w *withoutCancelCtx) Err() (err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*withoutCancelCtx).Err called on nil"))
	}
	return nil
}

func WithDeadline(parent Context, d time.Time) (ctx Context, cancel CancelFunc) {
	if parent == nil {
		moxierun.Fatal(moxierun.Lit("cannot create context from nil parent"))
	}
	if cur, ok := parent.Deadline(); ok && cur.Before(d) {

		return WithCancel(parent)
	}
	c := newChild(parent)
	_ = c
	c.deadline = d
	c.hasDeadline = true
	if time.Until(d) <= 0 {

		c.cancel(true, DeadlineExceeded(), nil)
		return c, CancelFunc{c: c}
	}
	deadlines.add(c, d)
	return c, CancelFunc{c: c}
}

func WithTimeout(parent Context, timeout time.Duration) (ctx Context, cancel CancelFunc) {
	return WithDeadline(parent, func() time.Time {
		__moxie_recv := time.Now()
		_ = __moxie_recv
		return __moxie_recv.Add(timeout)
	}())
}

type Callback interface {
	Call()
}

type afterFunc struct {
	f    Callback
	done bool
}

type StopFunc struct {
	a *afterFunc
}

func (s *StopFunc) Stop() (stopped bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: context.(*StopFunc).Stop called on nil"))
	}
	if s.a.done {
		return false
	}
	s.a.done = true
	return true
}

func AfterFunc(ctx Context, f Callback) (stop StopFunc) {
	a := &afterFunc{f: f}
	_ = a
	if b, ok := ctx.(*breakerCtx); ok {
		if b.err != nil {
			a.done = true
			f.Call()
			return StopFunc{a: a}
		}
		b.afterFuncs = moxierun.Push(b.afterFuncs, a)
		return StopFunc{a: a}
	}

	if d := ctx.Done(); d != nil {
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-d:
					a.done = true
					f.Call()
					return StopFunc{a: a}
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						moxierun.Fatal(moxierun.Lit("context: parent does not support cancellation propagation"))
					}
				}
			}
		}

	}

	return StopFunc{a: a}
}

//mxtogo:generated stringer
func (v emptyCtx) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v breakerCtx) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CancelFunc) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CancelCauseFunc) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v deadlineEntry) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v deadlineScheduler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v withoutCancelCtx) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v afterFunc) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v StopFunc) String() string {
	return string(moxierun.Render(v))
}
