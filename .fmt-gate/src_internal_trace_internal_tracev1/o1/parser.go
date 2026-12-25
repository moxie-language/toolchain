package tracev1

import (
	"moxieout/bytes"
	"moxieout/cmp"
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/internal/trace/version"
	"moxieout/io"
	"moxieout/math"
	"moxieout/moxierun"
	"moxieout/slices"
	"moxieout/sort"
)

type Timestamp int64

type Event struct {
	Ts    Timestamp
	G     uint64
	Arg0  uint64
	Arg1  uint64
	Arg2  uint64
	Arg3  uint64
	StkID uint32
	P     int32
	Type  EventType
}

func (e *Event) Arg(i int32) (v uint64) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Event).Arg called on nil"))
	}
	switch i {
	case 1:
		return e.Arg1
	case 2:
		return e.Arg2
	case 3:
		return e.Arg3
	}
	return e.Arg0
}

func (e *Event) SetArg(i int32, v uint64) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Event).SetArg called on nil"))
	}
	switch i {
	case 1:
		e.Arg1 = v
	case 2:
		e.Arg2 = v
	case 3:
		e.Arg3 = v
	default:
		e.Arg0 = v
	}
}

type Frame struct {
	PC   uint64
	Fn   uint64
	File uint64
	Line int32
}

const (
	FakeP    = 1000000 + 0
	TimerP   = 1000000 + 1
	NetpollP = 1000000 + 2
	SyscallP = 1000000 + 3
	GCP      = 1000000 + 4
	ProfileP = 1000000 + 5
)

type Trace struct {
	Version       version.Version
	Events        Events
	Stacks        map[uint32][]uint64
	PCs           map[uint64]Frame
	Strings       map[uint64][]byte
	InlineStrings [][]byte
}

type batchOffset struct {
	offset    int32
	numEvents int32
}

type parser struct {
	ver                  version.Version
	data                 []byte
	off                  int32
	strings              map[uint64][]byte
	inlineStrings        [][]byte
	inlineStringsMapping map[string]int32
	batchOffsets         map[int32][]batchOffset
	stacks               map[uint32][]uint64
	stacksData           []uint64
	ticksPerSec          int64
	pcs                  map[uint64]Frame
	cpuSamples           []Event
	timerGoids           map[uint64]bool
	args                 []uint64
	lastTs               Timestamp
	lastG                uint64
	lastGs               map[int32]uint64
	lastP                int32
}

func (p *parser) discard(n uint64) (okay bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).discard called on nil"))
	}
	if n > uint64(math.MaxInt) {
		return false
	}
	if noff := p.off + int32(n); noff < p.off || noff > int32(len(p.data)) {
		return false
	} else {
		p.off = noff
	}
	return true
}

func newParser(r io.Reader, ver version.Version) (p *parser, rerr error) {
	var buf []byte
	_ = buf
	if seeker, ok := r.(io.Seeker); ok {

		cur, err := seeker.Seek(0, io.SeekCurrent)
		_ = cur
		_ = err
		if err != nil {
			return nil, err
		}
		end, err := seeker.Seek(0, io.SeekEnd)
		_ = end
		_ = err
		if err != nil {
			return nil, err
		}
		_, err = seeker.Seek(cur, io.SeekStart)
		if err != nil {
			return nil, err
		}
		buf = make([]byte, end-cur)
		_, err = io.ReadFull(r, buf)
		if err != nil {
			return nil, err
		}
	} else {
		var err error
		_ = err
		buf, err = io.ReadAll(r)
		if err != nil {
			return nil, err
		}
	}
	return &parser{data: buf, ver: ver, timerGoids: map[uint64]bool{}}, nil
}

func Parse(r io.Reader, vers version.Version) (tr Trace, rerr error) {

	p, err := newParser(r, vers)
	_ = p
	_ = err
	if err != nil {
		return moxierun.Clone(Trace{}), err
	}
	return p.parse()
}

func clearData(p *parser) { p.data = nil }

func (p *parser) parse() (tr Trace, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).parse called on nil"))
	}
	defer clearData(p)

	p.strings = map[uint64][]byte{}
	p.batchOffsets = map[int32][]batchOffset{}
	p.lastGs = map[int32]uint64{}
	p.stacks = map[uint32][]uint64{}
	p.pcs = map[uint64]Frame{}
	p.inlineStringsMapping = map[string]int32{}
	if derr := p.collectBatchesAndCPUSamples(); derr != nil {
		return moxierun.Clone(Trace{}), derr
	}
	events, err := p.parseEventBatches()
	_ = events
	_ = err
	if err != nil {
		return moxierun.Clone(Trace{}), err
	}
	if p.ticksPerSec == 0 {
		return moxierun.Clone(Trace{}), errors.New(moxierun.Lit("no EvFrequency event"))
	}
	if events.Len() > 0 {

		minTs := events.Ptr(0).Ts
		_ = minTs

		freq := 1e9 / float64(p.ticksPerSec)
		_ = freq
		var ev *Event
		_ = ev
		for i := int32(0); i < events.Len(); i++ {
			ev = events.Ptr(i)
			ev.Ts = Timestamp(float64(ev.Ts-minTs) * freq)

			if p.timerGoids[ev.G] && ev.Type == EvGoUnblock {
				ev.P = TimerP
			}
			if ev.Type == EvGoSysExit {
				ev.P = SyscallP
			}
		}
	}
	if derr := p.postProcessTrace(events); derr != nil {
		return moxierun.Clone(Trace{}), derr
	}
	res := Trace{Version: p.ver, Events: events, Stacks: p.stacks, Strings: p.strings, InlineStrings: p.inlineStrings, PCs: p.pcs}
	_ = res
	return moxierun.Clone(res), nil
}

type rawEvent struct {
	typ         EventType
	args        []uint64
	sargs       [][]byte
	batchPid    int32
	batchOffset int32
}

type proc struct {
	pid    int32
	events []Event
	buf    []Event
	done   bool
}

var eventsBucketSize int32 = 524288

type Events struct {
	n       int32
	buckets [][]Event
	off     int32
}

func (l *Events) grow() (evp *Event) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Events).grow called on nil"))
	}
	a, b := l.index(l.n)
	_ = a
	_ = b
	if a >= int32(len(l.buckets)) {
		l.buckets = moxierun.Push(l.buckets, make([]Event, eventsBucketSize))
	}
	ptr := &l.buckets[a][b]
	_ = ptr
	l.n++
	return ptr
}

func (l *Events) append(v Event) (evp *Event) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Events).append called on nil"))
	}
	ptr := l.grow()
	_ = ptr
	*ptr = v
	return ptr
}

func (l *Events) Ptr(i int32) (evp *Event) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Events).Ptr called on nil"))
	}
	a, b := l.index(i + l.off)
	_ = a
	_ = b
	return &l.buckets[a][b]
}

func (l *Events) index(i int32) (a int32, b int32) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Events).index called on nil"))
	}

	return int32(uint32(i) / uint32(eventsBucketSize)), int32(uint32(i) % uint32(eventsBucketSize))
}

func (l *Events) Len() (n int32) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Events).Len called on nil"))
	}
	return l.n - l.off
}

func (l *Events) Less(i int32, j int32) (less bool) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Events).Less called on nil"))
	}
	return l.Ptr(i).Ts < l.Ptr(j).Ts
}

func (l *Events) Swap(i int32, j int32) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Events).Swap called on nil"))
	}
	*l.Ptr(i), *l.Ptr(j) = *l.Ptr(j), *l.Ptr(i)
}

func (l *Events) Pop() (evp *Event, okay bool) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Events).Pop called on nil"))
	}
	if l.off == l.n {
		return nil, false
	}
	a, b := l.index(l.off)
	_ = a
	_ = b
	ptr := &l.buckets[a][b]
	_ = ptr
	l.off++
	if b == eventsBucketSize-1 || l.off == l.n {

		l.buckets[a] = nil
	}
	return ptr, true
}

func (l *Events) Peek() (evp *Event, okay bool) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Events).Peek called on nil"))
	}
	if l.off == l.n {
		return nil, false
	}
	a, b := l.index(l.off)
	_ = a
	_ = b
	return &l.buckets[a][b], true
}

func (l *Events) All(yield func(ev *Event) bool) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Events).All called on nil"))
	}
	for i := int32(0); i < l.Len(); i++ {
		a, b := l.index(i + l.off)
		_ = a
		_ = b
		ptr := &l.buckets[a][b]
		_ = ptr
		if !yield(ptr) {
			return
		}
	}
}

func (p *parser) parseEventBatches() (out Events, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).parseEventBatches called on nil"))
	}

	slices.SortFunc(p.cpuSamples, func(a Event, b Event) int32 {
		return cmp.Compare(a.Ts, b.Ts)
	})
	allProcs := make([]proc, 0, int32(len(p.batchOffsets)))
	_ = allProcs
	for _, pid := range moxierun.SortedKeys(p.batchOffsets) {
		_ = pid
		allProcs = moxierun.Push(allProcs, proc{pid: pid})
	}

	allProcs = moxierun.Push(allProcs, proc{pid: ProfileP, events: p.cpuSamples})
	events := Events{}
	_ = events

	gs := map[uint64]gState{}
	_ = gs

	var frontier []orderEvent
	_ = frontier
	var f orderEvent
	_ = f
	availableProcs := make([]*proc, int32(len(allProcs)))
	_ = availableProcs
	for __moxie_i := range allProcs {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		availableProcs[i] = &allProcs[i]
	}
	for {
	pidLoop:
		for i := int32(0); i < int32(len(availableProcs)); i++ {
			pr := availableProcs[i]
			_ = pr
			for int32(len(pr.events)) == 0 {

				evs, err := p.loadBatch(pr.pid, moxierun.Resize(pr.buf, 0))
				_ = evs
				_ = err
				pr.buf = moxierun.Resize(evs, 0)
				if err == io.EOF {

					pr.done = true
					availableProcs[i], availableProcs[int32(len(availableProcs))-1] = availableProcs[int32(len(availableProcs))-1], availableProcs[i]
					availableProcs = moxierun.Resize(availableProcs, int32(len(availableProcs))-1)

					i--
					continue pidLoop
				} else if err != nil {
					return moxierun.Clone(Events{}), err
				} else {
					pr.events = evs
				}
			}
			ev := &pr.events[0]
			_ = ev
			eg, einit, _ := stateTransition(ev)
			_ = eg
			_ = einit

			if !transitionReady(eg, gs[eg], einit) {
				continue
			}
			pr.events = moxierun.Reslice(pr.events, int32(1), int32(len(pr.events)))
			availableProcs[i], availableProcs[int32(len(availableProcs))-1] = availableProcs[int32(len(availableProcs))-1], availableProcs[i]
			availableProcs = moxierun.Resize(availableProcs, int32(len(availableProcs))-1)
			frontier = orderEventPush(frontier, orderEvent{*ev, pr})

			i--
		}
		if int32(len(frontier)) == 0 {
			for __moxie_i := range allProcs {
				_ = __moxie_i
				var i int32 = int32(__moxie_i)
				_ = i
				if !allProcs[i].done {
					return moxierun.Clone(Events{}), fmt.Errorf(moxierun.Lit("no consistent ordering of events possible"))
				}
			}
			break
		}
		frontier, f = orderEventPop(frontier)

		g, istate, next := stateTransition(&f.ev)
		_ = g
		_ = istate
		_ = next

		switch f.ev.Type {
		case EvGoStartLocal:
			f.ev.Type = EvGoStart
		case EvGoUnblockLocal:
			f.ev.Type = EvGoUnblock
		case EvGoSysExitLocal:
			f.ev.Type = EvGoSysExit
		}
		events.append(f.ev)
		if err := transition(gs, g, istate, next); err != nil {
			return moxierun.Clone(Events{}), err
		}
		availableProcs = moxierun.Push(availableProcs, f.proc)
	}

	if !sort.IsSorted(&events) {
		return moxierun.Clone(Events{}), ErrTimeOrder
	}

	lastSysBlock := map[uint64]Timestamp{}
	_ = lastSysBlock
	for i := int32(0); i < events.Len(); i++ {
		ev := events.Ptr(i)
		_ = ev
		switch ev.Type {
		case EvGoSysBlock, EvGoInSyscall:
			lastSysBlock[ev.G] = ev.Ts
		case EvGoSysExit:
			ts := Timestamp(ev.Arg(2))
			if ts == 0 {
				continue
			}
			block := lastSysBlock[ev.G]
			if block == 0 {
				return moxierun.Clone(Events{}), fmt.Errorf(moxierun.Lit("stray syscall exit"))
			}
			if ts < block {
				return moxierun.Clone(Events{}), ErrTimeOrder
			}
			ev.Ts = ts
		}
	}
	sort.Stable(&events)
	return moxierun.Clone(events), nil
}

func (p *parser) collectBatchesAndCPUSamples() (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).collectBatchesAndCPUSamples called on nil"))
	}

	var raw rawEvent
	_ = raw
	var curP int32
	_ = curP
	var err error
	_ = err
	var bo batchOffset
	_ = bo
	var batches []batchOffset
	_ = batches
	var e Event
	_ = e
	var argOffset int32
	_ = argOffset
	var narg int32
	_ = narg
	var i int32
	_ = i
	for n := uint64(0); ; n++ {
		err = p.readRawEvent(skipArgs|skipStrings, &raw)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if raw.typ == EvNone {
			continue
		}
		if raw.typ == EvBatch {
			bo = batchOffset{offset: raw.batchOffset}
			p.batchOffsets[raw.batchPid] = moxierun.Push(p.batchOffsets[raw.batchPid], bo)
			curP = raw.batchPid
		}
		batches = p.batchOffsets[curP]
		if int32(len(batches)) == 0 {
			return fmt.Errorf(moxierun.Lit("read event %d with current P of %d, but P has no batches yet"), raw.typ, curP)
		}
		batches[int32(len(batches))-1].numEvents++
		if raw.typ == EvCPUSample {
			e = Event{Type: raw.typ}
			argOffset = 1
			narg = raw.argNum()
			if int32(len(raw.args)) != narg {
				return fmt.Errorf(moxierun.Lit("CPU sample has wrong number of arguments: want %d, got %d"), narg, int32(len(raw.args)))
			}
			for i = argOffset; i < narg; i++ {
				if i == narg-1 {
					e.StkID = uint32(raw.args[i])
				} else {
					e.SetArg(i-argOffset, raw.args[i])
				}
			}
			e.Ts = Timestamp(e.Arg(0))
			e.P = int32(e.Arg(1))
			e.G = e.Arg(2)
			e.SetArg(0, 0)

			p.cpuSamples = moxierun.Push(p.cpuSamples, e)
		}
	}
	return nil
}

const (
	skipArgs    = 1 << 0
	skipStrings = 1 << 1
)

func (p *parser) readByte() (val byte, okay bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).readByte called on nil"))
	}
	if p.off < int32(len(p.data)) && p.off >= 0 {
		b := p.data[p.off]
		_ = b
		p.off++
		return b, true
	} else {
		return 0, false
	}
	panic("moxie: unreachable")
}

func (p *parser) readFull(n int32) (out []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).readFull called on nil"))
	}
	if p.off >= int32(len(p.data)) || p.off < 0 || p.off+n > int32(len(p.data)) {

		return nil, io.ErrUnexpectedEOF
	}
	buf := moxierun.Reslice(p.data, int32(p.off), int32(p.off+n))
	_ = buf
	p.off += n
	return []byte(buf), nil
}

func (p *parser) readRawEvent(flags uint32, ev *rawEvent) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).readRawEvent called on nil"))
	}

	var inlineArgs int32 = 3
	_ = inlineArgs

	b, ok := p.readByte()
	_ = b
	_ = ok
	if !ok {
		return io.EOF
	}
	typ := EventType(b << 2 >> 2)
	_ = typ

	narg := b>>6 + 1
	_ = narg
	ed := EventDescriptions()
	_ = ed
	if typ == EvNone || typ >= EvCount || ed[typ].minVersion > p.ver {
		return fmt.Errorf(moxierun.Lit("unknown event type %d"), typ)
	}
	switch typ {
	case EvString:
		if flags&skipStrings != 0 {

			if _, serr := p.readVal(); serr != nil {
				return errMalformedVarint
			}
			ln, err := p.readVal()
			_ = ln
			_ = err
			if err != nil {
				return err
			}
			if !p.discard(ln) {
				return fmt.Errorf(moxierun.Lit("failed to read trace: %w"), io.EOF)
			}
		} else {

			id, err := p.readVal()
			_ = id
			_ = err
			if err != nil {
				return err
			}
			if id == 0 {
				return errors.New(moxierun.Lit("string has invalid id 0"))
			}
			if int32(len(p.strings[id])) != 0 {
				return fmt.Errorf(moxierun.Lit("string has duplicate id %d"), id)
			}
			var ln uint64
			_ = ln
			ln, err = p.readVal()
			if err != nil {
				return err
			}
			if ln == 0 {
				return errors.New(moxierun.Lit("string has invalid length 0"))
			}
			if ln > 1e6 {
				return fmt.Errorf(moxierun.Lit("string has too large length %d"), ln)
			}
			buf, err := p.readFull(int32(ln))
			_ = buf
			_ = err
			if err != nil {
				return fmt.Errorf(moxierun.Lit("failed to read trace: %w"), err)
			}
			p.strings[id] = []byte(buf)
		}
		ev.typ = EvNone
		return nil
	case EvBatch:
		if want := byte(2); narg != want {
			return fmt.Errorf(moxierun.Lit("EvBatch has wrong number of arguments: got %d, want %d"), narg, want)
		}

		off := p.off - 1
		pid, err := p.readVal()
		if err != nil {
			return err
		}
		if pid != math.MaxUint64 && pid > uint64(math.MaxInt32) {
			return fmt.Errorf(moxierun.Lit("processor ID %d is larger than maximum of %d"), pid, uint64(math.MaxUint))
		}
		var pid32 int32
		if pid == math.MaxUint64 {
			pid32 = -1
		} else {
			pid32 = int32(pid)
		}
		v, err := p.readVal()
		if err != nil {
			return err
		}
		*ev = rawEvent{typ: EvBatch, args: moxierun.Resize(p.args, 0), batchPid: pid32, batchOffset: off}
		ev.args = moxierun.Push(ev.args, pid, v)
		return nil
	default:
		*ev = rawEvent{typ: typ, args: moxierun.Resize(p.args, 0)}
		if narg <= byte(inlineArgs) {
			if flags&uint32(skipArgs) == 0 {
				var v uint64
				_ = v
				var err error
				_ = err
				for i := int32(0); i < int32(narg); i++ {
					v, err = p.readVal()
					if err != nil {
						return fmt.Errorf(moxierun.Lit("failed to read event %d argument: %w"), typ, err)
					}
					ev.args = moxierun.Push(ev.args, v)
				}
			} else {
				for i := int32(0); i < int32(narg); i++ {
					if _, err := p.readVal(); err != nil {
						return fmt.Errorf(moxierun.Lit("failed to read event %d argument: %w"), typ, errMalformedVarint)
					}
				}
			}
		} else {

			v, err := p.readVal()
			_ = v
			_ = err
			if err != nil {
				return fmt.Errorf(moxierun.Lit("failed to read event %d argument: %w"), typ, err)
			}
			if limit := uint64(2048); v > limit {

				return fmt.Errorf(moxierun.Lit("failed to read event %d argument: length-prefixed argument too big: %d bytes, limit is %d"), typ, v, limit)
			}
			if flags&skipArgs == 0 || typ == EvCPUSample {
				buf, berr := p.readFull(int32(v))
				_ = buf
				_ = berr
				if berr != nil {
					return fmt.Errorf(moxierun.Lit("failed to read trace: %w"), berr)
				}
				for int32(len(buf)) > 0 {
					v, buf, berr = readValFrom(buf)
					if berr != nil {
						return berr
					}
					ev.args = moxierun.Push(ev.args, v)
				}
			} else {

				if !p.discard(v) {
					return fmt.Errorf(moxierun.Lit("failed to read trace: %w"), io.EOF)
				}
			}
			if typ == EvUserLog {

				if flags&uint32(skipArgs) == 0 {

					s, serr := p.readStr()
					_ = s
					_ = serr
					if serr != nil {
						return serr
					}
					ev.sargs = moxierun.Push(ev.sargs, s)
				} else {

					sv, sverr := p.readVal()
					_ = sv
					_ = sverr
					if sverr != nil {
						return sverr
					}
					if !p.discard(sv) {
						return io.EOF
					}
				}
			}
		}
		p.args = moxierun.Resize(ev.args, 0)
		return nil
	}
	panic("moxie: unreachable")
}

func (p *parser) loadBatch(pid int32, events []Event) (out []Event, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).loadBatch called on nil"))
	}
	offsets := p.batchOffsets[pid]
	_ = offsets
	if int32(len(offsets)) == 0 {
		return nil, io.EOF
	}
	n := offsets[0].numEvents
	_ = n
	offset := offsets[0].offset
	_ = offset
	offsets = moxierun.Reslice(offsets, int32(1), int32(len(offsets)))
	p.batchOffsets[pid] = offsets
	p.off = offset
	if int32(cap(events)) < n {
		events = make([]Event, 0, n)
	}
	gotHeader := false
	_ = gotHeader
	var raw rawEvent
	_ = raw
	var ev Event
	_ = ev
	var err error
	_ = err
	for {
		err = p.readRawEvent(0, &raw)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if raw.typ == EvNone || raw.typ == EvCPUSample {
			continue
		}
		if raw.typ == EvBatch {
			if gotHeader {
				break
			} else {
				gotHeader = true
			}
		}
		err = p.parseEvent(&raw, &ev)
		if err != nil {
			return nil, err
		}
		if ev.Type != EvNone {
			events = moxierun.Push(events, ev)
		}
	}
	return moxierun.Clone(events), nil
}

func (p *parser) readStr() (s []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).readStr called on nil"))
	}
	sz, err := p.readVal()
	_ = sz
	_ = err
	if err != nil {
		return moxierun.Lit(""), err
	}
	if sz == 0 {
		return moxierun.Lit(""), nil
	}
	if sz > 1e6 {
		return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("string is too large (len=%d)"), sz)
	}
	buf, err := p.readFull(int32(sz))
	_ = buf
	_ = err
	if err != nil {
		return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("failed to read trace: %w"), err)
	}
	return []byte([]byte(buf)), nil
}

func (p *parser) parseEvent(raw *rawEvent, ev *Event) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).parseEvent called on nil"))
	}
	ed2 := EventDescriptions()
	_ = ed2
	desc := &ed2[raw.typ]
	_ = desc
	if int32(len(desc.Name)) == 0 {
		return fmt.Errorf(moxierun.Lit("missing description for event type %d"), raw.typ)
	}
	narg := raw.argNum()
	_ = narg
	if int32(len(raw.args)) != narg {
		return fmt.Errorf(moxierun.Lit("%s has wrong number of arguments: want %d, got %d"), desc.Name, narg, int32(len(raw.args)))
	}
	switch raw.typ {
	case EvBatch:
		p.lastGs[p.lastP] = p.lastG
		if raw.args[0] != math.MaxUint64 && raw.args[0] > uint64(math.MaxInt32) {
			return fmt.Errorf(moxierun.Lit("processor ID %d is larger than maximum of %d"), raw.args[0], uint64(math.MaxInt32))
		}
		if raw.args[0] == math.MaxUint64 {
			p.lastP = -1
		} else {
			p.lastP = int32(raw.args[0])
		}
		p.lastG = p.lastGs[p.lastP]
		p.lastTs = Timestamp(raw.args[1])
	case EvFrequency:
		p.ticksPerSec = int64(raw.args[0])
		if p.ticksPerSec <= 0 {

			return ErrTimeOrder
		}
	case EvTimerGoroutine:
		p.timerGoids[raw.args[0]] = true
	case EvStack:
		if int32(len(raw.args)) < 2 {
			return fmt.Errorf(moxierun.Lit("EvStack has wrong number of arguments: want at least 2, got %d"), int32(len(raw.args)))
		}
		size := raw.args[1]
		if size > 1000 {
			return fmt.Errorf(moxierun.Lit("EvStack has bad number of frames: %d"), size)
		}
		want := 2 + 4*size
		if uint64(int32(len(raw.args))) != want {
			return fmt.Errorf(moxierun.Lit("EvStack has wrong number of arguments: want %d, got %d"), want, int32(len(raw.args)))
		}
		id := uint32(raw.args[0])
		if id != 0 && size > 0 {
			stk := p.allocateStack(size)
			_ = stk
			var pc uint64
			_ = pc
			var fn uint64
			_ = fn
			var file uint64
			_ = file
			var line uint64
			_ = line
			for i := int32(0); i < int32(size); i++ {
				pc = raw.args[2+i*4+0]
				fn = raw.args[2+i*4+1]
				file = raw.args[2+i*4+2]
				line = raw.args[2+i*4+3]
				stk[i] = pc
				if _, ok := p.pcs[pc]; !ok {
					p.pcs[pc] = Frame{PC: pc, Fn: fn, File: file, Line: int32(line)}
				}
			}
			p.stacks[id] = stk
		}
	case EvCPUSample:

	default:
		*ev = Event{Type: raw.typ, P: p.lastP, G: p.lastG}
		var argOffset int32
		ev.Ts = p.lastTs + Timestamp(raw.args[0])
		argOffset = 1
		p.lastTs = ev.Ts
		for i := argOffset; i < narg; i++ {
			if i == narg-1 && desc.Stack {
				ev.StkID = uint32(raw.args[i])
			} else {
				ev.SetArg(i-argOffset, raw.args[i])
			}
		}
		switch raw.typ {
		case EvGoStart, EvGoStartLocal, EvGoStartLabel:
			p.lastG = ev.Arg(0)
			ev.G = p.lastG
		case EvGoEnd, EvGoStop, EvGoSched, EvGoPreempt, EvGoSleep, EvGoBlock, EvGoBlockSend, EvGoBlockRecv, EvGoBlockSelect, EvGoBlockSync, EvGoBlockCond, EvGoBlockNet, EvGoSysBlock, EvGoBlockGC:
			p.lastG = 0
		case EvGoSysExit, EvGoWaiting, EvGoInSyscall:
			ev.G = ev.Arg(0)
		case EvUserTaskCreate:

		case EvUserRegion:

		case EvUserLog:

			if id, ok := p.inlineStringsMapping[string(raw.sargs[0])]; ok {
				ev.SetArg(3, uint64(id))
			} else {
				var nid int32 = int32(len(p.inlineStrings))
				_ = nid
				p.inlineStringsMapping[string(raw.sargs[0])] = nid
				p.inlineStrings = moxierun.Push(p.inlineStrings, raw.sargs[0])
				ev.SetArg(3, uint64(nid))
			}
		}
		return nil
	}
	ev.Type = EvNone
	return nil
}

var ErrTimeOrder error

func (p *parser) postProcessTrace(events Events) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).postProcessTrace called on nil"))
	}
	const (
		stDead     = 0
		stRunnable = 1
		stRunning  = 2
		stWaiting  = 3
	)
	_ = stDead
	_ = stRunnable
	_ = stRunning
	_ = stWaiting

	type gdesc struct {
		state        int32
		ev           *Event
		evStart      *Event
		evCreate     *Event
		evMarkAssist *Event
	}

	type pdesc struct {
		running bool
		g       uint64
		evSweep *Event
	}

	gs := map[uint64]gdesc{}
	_ = gs
	ps := map[int32]pdesc{}
	_ = ps
	tasks := map[uint64]*Event{}
	_ = tasks
	activeRegions := map[uint64][]*Event{}
	_ = activeRegions
	gs[0] = gdesc{state: stRunning}
	var evGC, evSTW *Event
	_ = evGC
	_ = evSTW
	checkRunning := func(pd pdesc, g gdesc, ev *Event, allowG0 bool) error {
		ed3 := EventDescriptions()
		_ = ed3
		name := ed3[ev.Type].Name
		_ = name
		if g.state != stRunning {
			return fmt.Errorf(moxierun.Lit("g %d is not running while %s (time %d)"), ev.G, name, ev.Ts)
		}
		if pd.g != ev.G {
			return fmt.Errorf(moxierun.Lit("p %d is not running g %d while %s (time %d)"), ev.P, ev.G, name, ev.Ts)
		}
		if !allowG0 && ev.G == 0 {
			return fmt.Errorf(moxierun.Lit("g 0 did %s (time %d)"), name, ev.Ts)
		}
		return nil
	}
	_ = checkRunning
	for evIdx := int32(0); evIdx < events.Len(); evIdx++ {
		ev := events.Ptr(evIdx)
		_ = ev
		switch ev.Type {
		case EvProcStart:
			pd := ps[ev.P]
			if pd.running {
				return fmt.Errorf(moxierun.Lit("p %d is running before start (time %d)"), ev.P, ev.Ts)
			}
			pd.running = true
			ps[ev.P] = pd
		case EvProcStop:
			pd := ps[ev.P]
			if !pd.running {
				return fmt.Errorf(moxierun.Lit("p %d is not running before stop (time %d)"), ev.P, ev.Ts)
			}
			if pd.g != 0 {
				return fmt.Errorf(moxierun.Lit("p %d is running a goroutine %d during stop (time %d)"), ev.P, pd.g, ev.Ts)
			}
			pd.running = false
			ps[ev.P] = pd
		case EvGCStart:
			if evGC != nil {
				return fmt.Errorf(moxierun.Lit("previous GC is not ended before a new one (time %d)"), ev.Ts)
			}
			evGC = ev

			ev.P = GCP
		case EvGCDone:
			if evGC == nil {
				return fmt.Errorf(moxierun.Lit("bogus GC end (time %d)"), ev.Ts)
			}
			evGC = nil
		case EvSTWStart:
			evp := &evSTW
			if *evp != nil {
				return fmt.Errorf(moxierun.Lit("previous STW is not ended before a new one (time %d)"), ev.Ts)
			}
			*evp = ev
		case EvSTWDone:
			evp := &evSTW
			if *evp == nil {
				return fmt.Errorf(moxierun.Lit("bogus STW end (time %d)"), ev.Ts)
			}
			*evp = nil
		case EvGCSweepStart:
			pd := ps[ev.P]
			if pd.evSweep != nil {
				return fmt.Errorf(moxierun.Lit("previous sweeping is not ended before a new one (time %d)"), ev.Ts)
			}
			pd.evSweep = ev
			ps[ev.P] = pd
		case EvGCMarkAssistStart:
			g := gs[ev.G]
			if g.evMarkAssist != nil {
				return fmt.Errorf(moxierun.Lit("previous mark assist is not ended before a new one (time %d)"), ev.Ts)
			}
			g.evMarkAssist = ev
			gs[ev.G] = g
		case EvGCMarkAssistDone:

			g := gs[ev.G]
			if g.evMarkAssist != nil {
				g.evMarkAssist = nil
			}
			gs[ev.G] = g
		case EvGCSweepDone:
			pd := ps[ev.P]
			if pd.evSweep == nil {
				return fmt.Errorf(moxierun.Lit("bogus sweeping end (time %d)"), ev.Ts)
			}
			pd.evSweep = nil
			ps[ev.P] = pd
		case EvGoWaiting:
			g := gs[ev.G]
			if g.state != stRunnable {
				return fmt.Errorf(moxierun.Lit("g %d is not runnable before EvGoWaiting (time %d)"), ev.G, ev.Ts)
			}
			g.state = stWaiting
			g.ev = ev
			gs[ev.G] = g
		case EvGoInSyscall:
			g := gs[ev.G]
			if g.state != stRunnable {
				return fmt.Errorf(moxierun.Lit("g %d is not runnable before EvGoInSyscall (time %d)"), ev.G, ev.Ts)
			}
			g.state = stWaiting
			g.ev = ev
			gs[ev.G] = g
		case EvGoCreate:
			g := gs[ev.G]
			pd := ps[ev.P]
			if err := checkRunning(pd, g, ev, true); err != nil {
				return err
			}
			if _, ok := gs[ev.Arg(0)]; ok {
				return fmt.Errorf(moxierun.Lit("g %d already exists (time %d)"), ev.Arg(0), ev.Ts)
			}
			gs[ev.Arg(0)] = gdesc{state: stRunnable, ev: ev, evCreate: ev}
		case EvGoStart, EvGoStartLabel:
			g := gs[ev.G]
			pd := ps[ev.P]
			if g.state != stRunnable {
				return fmt.Errorf(moxierun.Lit("g %d is not runnable before start (time %d)"), ev.G, ev.Ts)
			}
			if pd.g != 0 {
				return fmt.Errorf(moxierun.Lit("p %d is already running g %d while start g %d (time %d)"), ev.P, pd.g, ev.G, ev.Ts)
			}
			g.state = stRunning
			g.evStart = ev
			pd.g = ev.G
			if g.evCreate != nil {
				ev.StkID = uint32(g.evCreate.Arg(1))
				g.evCreate = nil
			}
			if g.ev != nil {
				g.ev = nil
			}
			gs[ev.G] = g
			ps[ev.P] = pd
		case EvGoEnd, EvGoStop:
			g := gs[ev.G]
			pd := ps[ev.P]
			if err := checkRunning(pd, g, ev, false); err != nil {
				return err
			}
			g.evStart = nil
			g.state = stDead
			pd.g = 0
			if ev.Type == EvGoEnd {

				delete(activeRegions, ev.G)
			}
			gs[ev.G] = g
			ps[ev.P] = pd
		case EvGoSched, EvGoPreempt:
			g := gs[ev.G]
			pd := ps[ev.P]
			if err := checkRunning(pd, g, ev, false); err != nil {
				return err
			}
			g.state = stRunnable
			g.evStart = nil
			pd.g = 0
			g.ev = ev
			gs[ev.G] = g
			ps[ev.P] = pd
		case EvGoUnblock:
			g := gs[ev.G]
			pd := ps[ev.P]
			if g.state != stRunning {
				return fmt.Errorf(moxierun.Lit("g %d is not running while unpark (time %d)"), ev.G, ev.Ts)
			}
			if ev.P != TimerP && pd.g != ev.G {
				return fmt.Errorf(moxierun.Lit("p %d is not running g %d while unpark (time %d)"), ev.P, ev.G, ev.Ts)
			}
			g1 := gs[ev.Arg(0)]
			if g1.state != stWaiting {
				return fmt.Errorf(moxierun.Lit("g %d is not waiting before unpark (time %d)"), ev.Arg(0), ev.Ts)
			}
			if g1.ev != nil && g1.ev.Type == EvGoBlockNet {
				ev.P = NetpollP
			}
			g1.state = stRunnable
			g1.ev = ev
			gs[ev.Arg(0)] = g1
		case EvGoSysCall:
			g := gs[ev.G]
			pd := ps[ev.P]
			if err := checkRunning(pd, g, ev, false); err != nil {
				return err
			}
			g.ev = ev
			gs[ev.G] = g
		case EvGoSysBlock:
			g := gs[ev.G]
			pd := ps[ev.P]
			if err := checkRunning(pd, g, ev, false); err != nil {
				return err
			}
			g.state = stWaiting
			g.evStart = nil
			pd.g = 0
			gs[ev.G] = g
			ps[ev.P] = pd
		case EvGoSysExit:
			g := gs[ev.G]
			if g.state != stWaiting {
				return fmt.Errorf(moxierun.Lit("g %d is not waiting during syscall exit (time %d)"), ev.G, ev.Ts)
			}
			g.state = stRunnable
			g.ev = ev
			gs[ev.G] = g
		case EvGoSleep, EvGoBlock, EvGoBlockSend, EvGoBlockRecv, EvGoBlockSelect, EvGoBlockSync, EvGoBlockCond, EvGoBlockNet, EvGoBlockGC:
			g := gs[ev.G]
			pd := ps[ev.P]
			if err := checkRunning(pd, g, ev, false); err != nil {
				return err
			}
			g.state = stWaiting
			g.ev = ev
			g.evStart = nil
			pd.g = 0
			gs[ev.G] = g
			ps[ev.P] = pd
		case EvUserTaskCreate:
			taskid := ev.Arg(0)
			if prevEv, ok := tasks[taskid]; ok {
				return fmt.Errorf(moxierun.Lit("task id conflicts (id:%d), %q vs %q"), taskid, ev, prevEv)
			}
			tasks[ev.Arg(0)] = ev
		case EvUserTaskEnd:
			taskid := ev.Arg(0)
			delete(tasks, taskid)
		case EvUserRegion:
			mode := ev.Arg(1)
			regions := activeRegions[ev.G]
			if mode == 0 {

				activeRegions[ev.G] = moxierun.Push(regions, ev)
			} else if mode == 1 {
				var n int32 = int32(len(regions))
				_ = n
				if n > 0 {

					s := regions[n-1]
					_ = s
					if s.Arg(0) != ev.Arg(0) || s.Arg(2) != ev.Arg(2) {

						return fmt.Errorf(moxierun.Lit("misuse of region in goroutine %d: span end %q when the inner-most active span start event is %q"), ev.G, ev, s)
					}
					if n > 1 {
						activeRegions[ev.G] = moxierun.Reslice(regions, int32(0), int32(n-1))
					} else {
						delete(activeRegions, ev.G)
					}
				}
			} else {
				return fmt.Errorf(moxierun.Lit("invalid user region mode: %q"), ev)
			}
		}
		if ev.StkID != 0 && int32(len(p.stacks[ev.StkID])) == 0 {

			ev.StkID = 0
		}
	}

	return nil
}

var errMalformedVarint error

func (p *parser) readVal() (val uint64, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).readVal called on nil"))
	}
	v, n := binary.Uvarint(moxierun.Reslice(p.data, int32(p.off), int32(len(p.data))))
	_ = v
	_ = n
	if n <= 0 {
		return 0, errMalformedVarint
	}
	p.off += n
	return v, nil
}

func readValFrom(buf []byte) (val uint64, rem []byte, rerr error) {
	v, n := binary.Uvarint(buf)
	_ = v
	_ = n
	if n <= 0 {
		return 0, nil, errMalformedVarint
	}
	return v, []byte(moxierun.Reslice(buf, int32(n), int32(len(buf)))), nil
}

func (ev Event) String() (out string) {
	ed4 := EventDescriptions()
	_ = ed4
	desc := &ed4[ev.Type]
	_ = desc
	w := &bytes.Buffer{}
	_ = w
	fmt.Fprintf(w, moxierun.Lit("%d %s p=%d g=%d stk=%d"), ev.Ts, desc.Name, ev.P, ev.G, ev.StkID)
	for __moxie_i, a := range desc.Args {
		_ = __moxie_i
		_ = a
		var i int32 = int32(__moxie_i)
		_ = i
		fmt.Fprintf(w, moxierun.Lit(" %s=%d"), a, ev.Arg(i))
	}
	return string(w.String())
}

func (raw *rawEvent) argNum() (n int32) {
	if raw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*rawEvent).argNum called on nil"))
	}
	ed5 := EventDescriptions()
	_ = ed5
	desc := &ed5[raw.typ]
	_ = desc
	if raw.typ == EvStack {
		return int32(len(raw.args))
	}
	var narg int32 = int32(len(desc.Args))
	_ = narg
	if desc.Stack {
		narg++
	}
	switch raw.typ {
	case EvBatch, EvFrequency, EvTimerGoroutine:
		return narg
	}
	narg++
	return narg
}

type EventType uint8

var EvNone EventType = 0

var EvBatch EventType = 1

var EvFrequency EventType = 2

var EvStack EventType = 3

var EvGomaxprocs EventType = 4

var EvProcStart EventType = 5

var EvProcStop EventType = 6

var EvGCStart EventType = 7

var EvGCDone EventType = 8

var EvSTWStart EventType = 9

var EvSTWDone EventType = 10

var EvGCSweepStart EventType = 11

var EvGCSweepDone EventType = 12

var EvGoCreate EventType = 13

var EvGoStart EventType = 14

var EvGoEnd EventType = 15

var EvGoStop EventType = 16

var EvGoSched EventType = 17

var EvGoPreempt EventType = 18

var EvGoSleep EventType = 19

var EvGoBlock EventType = 20

var EvGoUnblock EventType = 21

var EvGoBlockSend EventType = 22

var EvGoBlockRecv EventType = 23

var EvGoBlockSelect EventType = 24

var EvGoBlockSync EventType = 25

var EvGoBlockCond EventType = 26

var EvGoBlockNet EventType = 27

var EvGoSysCall EventType = 28

var EvGoSysExit EventType = 29

var EvGoSysBlock EventType = 30

var EvGoWaiting EventType = 31

var EvGoInSyscall EventType = 32

var EvHeapAlloc EventType = 33

var EvHeapGoal EventType = 34

var EvTimerGoroutine EventType = 35

var EvFutileWakeup EventType = 36

var EvString EventType = 37

var EvGoStartLocal EventType = 38

var EvGoUnblockLocal EventType = 39

var EvGoSysExitLocal EventType = 40

var EvGoStartLabel EventType = 41

var EvGoBlockGC EventType = 42

var EvGCMarkAssistStart EventType = 43

var EvGCMarkAssistDone EventType = 44

var EvUserTaskCreate EventType = 45

var EvUserTaskEnd EventType = 46

var EvUserRegion EventType = 47

var EvUserLog EventType = 48

var EvCPUSample EventType = 49

var EvCount EventType = 50

func EventDescriptions() (descs []struct {
	Name       []byte
	minVersion version.Version
	Stack      bool
	Args       [][]byte
	SArgs      [][]byte
}) {

	return []struct {
		Name       []byte
		minVersion version.Version
		Stack      bool
		Args       [][]byte
		SArgs      [][]byte
	}{0: {moxierun.Lit("None"), 5, false, [][]byte{}, nil}, 1: {moxierun.Lit("Batch"), 5, false, [][]byte{moxierun.Lit("p"), moxierun.Lit("ticks")}, nil}, 2: {moxierun.Lit("Frequency"), 5, false, [][]byte{moxierun.Lit("freq")}, nil}, 3: {moxierun.Lit("Stack"), 5, false, [][]byte{moxierun.Lit("id"), moxierun.Lit("siz")}, nil}, 4: {moxierun.Lit("Gomaxprocs"), 5, true, [][]byte{moxierun.Lit("procs")}, nil}, 5: {moxierun.Lit("ProcStart"), 5, false, [][]byte{moxierun.Lit("thread")}, nil}, 6: {moxierun.Lit("ProcStop"), 5, false, [][]byte{}, nil}, 7: {moxierun.Lit("GCStart"), 5, true, [][]byte{moxierun.Lit("seq")}, nil}, 8: {moxierun.Lit("GCDone"), 5, false, [][]byte{}, nil}, 9: {moxierun.Lit("GCSTWStart"), 5, false, [][]byte{moxierun.Lit("kindid")}, [][]byte{moxierun.Lit("kind")}}, 10: {moxierun.Lit("GCSTWDone"), 5, false, [][]byte{}, nil}, 11: {moxierun.Lit("GCSweepStart"), 5, true, [][]byte{}, nil}, 12: {moxierun.Lit("GCSweepDone"), 5, false, [][]byte{moxierun.Lit("swept"), moxierun.Lit("reclaimed")}, nil}, 13: {moxierun.Lit("GoCreate"), 5, true, [][]byte{moxierun.Lit("g"), moxierun.Lit("stack")}, nil}, 14: {moxierun.Lit("GoStart"), 5, false, [][]byte{moxierun.Lit("g"), moxierun.Lit("seq")}, nil}, 15: {moxierun.Lit("GoEnd"), 5, false, [][]byte{}, nil}, 16: {moxierun.Lit("GoStop"), 5, true, [][]byte{}, nil}, 17: {moxierun.Lit("GoSched"), 5, true, [][]byte{}, nil}, 18: {moxierun.Lit("GoPreempt"), 5, true, [][]byte{}, nil}, 19: {moxierun.Lit("GoSleep"), 5, true, [][]byte{}, nil}, 20: {moxierun.Lit("GoBlock"), 5, true, [][]byte{}, nil}, 21: {moxierun.Lit("GoUnblock"), 5, true, [][]byte{moxierun.Lit("g"), moxierun.Lit("seq")}, nil}, 22: {moxierun.Lit("GoBlockSend"), 5, true, [][]byte{}, nil}, 23: {moxierun.Lit("GoBlockRecv"), 5, true, [][]byte{}, nil}, 24: {moxierun.Lit("GoBlockSelect"), 5, true, [][]byte{}, nil}, 25: {moxierun.Lit("GoBlockSync"), 5, true, [][]byte{}, nil}, 26: {moxierun.Lit("GoBlockCond"), 5, true, [][]byte{}, nil}, 27: {moxierun.Lit("GoBlockNet"), 5, true, [][]byte{}, nil}, 28: {moxierun.Lit("GoSysCall"), 5, true, [][]byte{}, nil}, 29: {moxierun.Lit("GoSysExit"), 5, false, [][]byte{moxierun.Lit("g"), moxierun.Lit("seq"), moxierun.Lit("ts")}, nil}, 30: {moxierun.Lit("GoSysBlock"), 5, false, [][]byte{}, nil}, 31: {moxierun.Lit("GoWaiting"), 5, false, [][]byte{moxierun.Lit("g")}, nil}, 32: {moxierun.Lit("GoInSyscall"), 5, false, [][]byte{moxierun.Lit("g")}, nil}, 33: {moxierun.Lit("HeapAlloc"), 5, false, [][]byte{moxierun.Lit("mem")}, nil}, 34: {moxierun.Lit("HeapGoal"), 5, false, [][]byte{moxierun.Lit("mem")}, nil}, 35: {moxierun.Lit("TimerGoroutine"), 5, false, [][]byte{moxierun.Lit("g")}, nil}, 36: {moxierun.Lit("FutileWakeup"), 5, false, [][]byte{}, nil}, 37: {moxierun.Lit("String"), 7, false, [][]byte{}, nil}, 38: {moxierun.Lit("GoStartLocal"), 7, false, [][]byte{moxierun.Lit("g")}, nil}, 39: {moxierun.Lit("GoUnblockLocal"), 7, true, [][]byte{moxierun.Lit("g")}, nil}, 40: {moxierun.Lit("GoSysExitLocal"), 7, false, [][]byte{moxierun.Lit("g"), moxierun.Lit("ts")}, nil}, 41: {moxierun.Lit("GoStartLabel"), 8, false, [][]byte{moxierun.Lit("g"), moxierun.Lit("seq"), moxierun.Lit("labelid")}, [][]byte{moxierun.Lit("label")}}, 42: {moxierun.Lit("GoBlockGC"), 8, true, [][]byte{}, nil}, 43: {moxierun.Lit("GCMarkAssistStart"), 9, true, [][]byte{}, nil}, 44: {moxierun.Lit("GCMarkAssistDone"), 9, false, [][]byte{}, nil}, 45: {moxierun.Lit("UserTaskCreate"), 11, true, [][]byte{moxierun.Lit("taskid"), moxierun.Lit("pid"), moxierun.Lit("typeid")}, [][]byte{moxierun.Lit("name")}}, 46: {moxierun.Lit("UserTaskEnd"), 11, true, [][]byte{moxierun.Lit("taskid")}, nil}, 47: {moxierun.Lit("UserRegion"), 11, true, [][]byte{moxierun.Lit("taskid"), moxierun.Lit("mode"), moxierun.Lit("typeid")}, [][]byte{moxierun.Lit("name")}}, 48: {moxierun.Lit("UserLog"), 11, true, [][]byte{moxierun.Lit("id"), moxierun.Lit("keyid")}, [][]byte{moxierun.Lit("category"), moxierun.Lit("message")}}, 49: {moxierun.Lit("CPUSample"), 19, true, [][]byte{moxierun.Lit("ts"), moxierun.Lit("p"), moxierun.Lit("g")}, nil}, 255: {}}

}

func (p *parser) allocateStack(size uint64) (stk []uint64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*parser).allocateStack called on nil"))
	}
	if size == 0 {
		return nil
	}

	out := p.stacksData
	_ = out
	if uint64(int32(len(out))) < size {
		out = make([]uint64, 1024*128)
	}
	p.stacksData = moxierun.Reslice(out, int32(size), int32(len(out)))
	return moxierun.Reslice3(out, int32(0), int32(size), int32(size))
}

func (tr *Trace) STWReason(kindID uint64) (reason STWReason) {
	if tr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tracev1.(*Trace).STWReason called on nil"))
	}
	if tr.Version < 21 {
		if kindID == 0 || kindID == 1 {
			return STWReason(kindID + 1)
		} else {
			return STWUnknown
		}
	} else if tr.Version == 21 {
		if kindID < uint64(NumSTWReasons) {
			return STWReason(kindID)
		} else {
			return STWUnknown
		}
	} else {
		return STWUnknown
	}
	panic("moxie: unreachable")
}

type STWReason int32

var STWUnknown STWReason = 0

var STWGCMarkTermination STWReason = 1

var STWGCSweepTermination STWReason = 2

var STWWriteHeapDump STWReason = 3

var STWGoroutineProfile STWReason = 4

var STWGoroutineProfileCleanup STWReason = 5

var STWAllGoroutinesStackTrace STWReason = 6

var STWReadMemStats STWReason = 7

var STWAllThreadsSyscall STWReason = 8

var STWGOMAXPROCS STWReason = 9

var STWStartTrace STWReason = 10

var STWStopTrace STWReason = 11

var STWCountPagesInUse STWReason = 12

var STWReadMetricsSlow STWReason = 13

var STWReadMemStatsSlow STWReason = 14

var STWPageCachePagesLeaked STWReason = 15

var STWResetDebugLog STWReason = 16

var NumSTWReasons int32 = 17

func init() {
	ErrTimeOrder = errors.New(moxierun.Lit("time stamps out of order"))
	errMalformedVarint = errors.New(moxierun.Lit("malformatted base-128 varint"))
}

//mxtogo:generated stringer
func (v Frame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Trace) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v batchOffset) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v parser) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v rawEvent) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v proc) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Events) String() string {
	return string(moxierun.Render(v))
}
