package trace

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/slices"

	"moxieout/internal/trace/internal/tracev1"
	"moxieout/internal/trace/tracev2"
	"moxieout/internal/trace/version"
)

type Reader struct {
	version      version.Version
	r            *bufio.Reader
	lastTs       Time
	gen          *generation
	spill        *spilledBatch
	spillErr     error
	spillErrSync bool
	frontier     []*batchCursor
	cpuSamples   []cpuSample
	order        ordering
	syncs        int32
	done         bool
	v1Events     *traceV1Converter
}

func NewReader(r io.Reader) (out *Reader, rerr error) {
	br := bufio.NewReader(r)
	_ = br
	v, herr := version.ReadHeader(br)
	_ = v
	_ = herr
	if herr != nil {
		return nil, herr
	}
	switch v {
	case version.Go111, version.Go119, version.Go121:
		tr, terr := tracev1.Parse(br, v)
		if terr != nil {
			return nil, terr
		}
		return &Reader{v1Events: convertV1Trace(tr)}, nil
	case version.Go122, version.Go123, version.Go125:
		return &Reader{version: v, r: br, order: ordering{traceVer: v, mStates: map[ThreadID]*mState{}, pStates: map[ProcID]*pState{}, gStates: map[GoID]*gState{}, activeTasks: map[TaskID]taskState{}}}, nil
	default:
		return nil, fmt.Errorf(moxierun.Lit("unknown or unsupported version go 1.%d"), v)
	}
	panic("moxie: unreachable")
}

func (r *Reader) ReadEvent() (e Event, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Reader).ReadEvent called on nil"))
	}

	if r.done {
		return moxierun.Clone(Event{}), io.EOF
	}

	if r.v1Events != nil {
		if r.syncs == 0 {

			pev, pok := r.v1Events.events.Peek()
			_ = pev
			_ = pok
			if pok {
				r.syncs++
				return moxierun.Clone(syncEvent(r.v1Events.evt, Time(pev.Ts-1), r.syncs)), nil
			}
		}
		nev, verr := r.v1Events.next()
		_ = nev
		_ = verr
		if verr == io.EOF {

			r.done = true
			r.syncs++
			return moxierun.Clone(syncEvent(nil, r.v1Events.lastTs+1, r.syncs)), nil
		} else if verr != nil {
			return moxierun.Clone(Event{}), verr
		}
		return moxierun.Clone(nev), nil
	}

	defer finishReadEvent(&e, &err, r)

	if qev, qok := r.order.Next(); qok {
		return moxierun.Clone(qev), nil
	}

	if int32(len(r.frontier)) == 0 && int32(len(r.cpuSamples)) == 0 {
		if r.spillErr != nil {
			if r.spillErrSync {
				return moxierun.Clone(Event{}), r.spillErr
			}
			r.spillErrSync = true
			r.syncs++
			return moxierun.Clone(syncEvent(nil, r.lastTs, r.syncs)), nil
		}
		if r.gen != nil && r.spill == nil {

			r.done = true
			r.syncs++
			return moxierun.Clone(syncEvent(nil, r.lastTs, r.syncs)), nil
		}

		r.gen, r.spill, r.spillErr = readGeneration(r.r, r.spill, r.version)
		if r.gen == nil {
			r.spillErrSync = true
			r.syncs++
			return moxierun.Clone(syncEvent(nil, r.lastTs, r.syncs)), nil
		}

		r.cpuSamples = r.gen.cpuSamples

		for _, m := range r.gen.batchMs {
			_ = m
			if ferr := r.addToFrontier(m); ferr != nil {
				return moxierun.Clone(Event{}), ferr
			}
		}
		r.syncs++

		return moxierun.Clone(syncEvent(r.gen.evTable, r.gen.freq.mul(r.gen.minTs), r.syncs)), nil
	}

	if int32(len(r.cpuSamples)) != 0 {
		if int32(len(r.frontier)) == 0 || r.cpuSamples[0].time < r.frontier[0].ev.time {
			cev := r.cpuSamples[0].asEvent(r.gen.evTable)
			_ = cev
			r.cpuSamples = moxierun.Reslice(r.cpuSamples, int32(1), int32(len(r.cpuSamples)))
			return moxierun.Clone(cev), nil
		}
	}

	if int32(len(r.frontier)) == 0 {
		return moxierun.Clone(Event{}), fmt.Errorf(moxierun.Lit("broken trace: frontier is empty:\n[gen=%d]\n\n%s\n%s\n"), r.gen.gen, dumpFrontier(r.frontier), dumpOrdering(&r.order))
	}
	aok, aerr := r.tryAdvance(0)
	_ = aok
	_ = aerr
	if aerr != nil {
		return moxierun.Clone(Event{}), aerr
	} else if !aok {

		slices.SortFunc(r.frontier, batchCursorCompare)
		success := false
		_ = success
		var aok2 bool
		_ = aok2
		var aerr2 error
		_ = aerr2
		for i := int32(1); i < int32(len(r.frontier)); i++ {
			aok2, aerr2 = r.tryAdvance(i)
			if aerr2 != nil {
				return moxierun.Clone(Event{}), aerr2
			} else if aok2 {
				success = true
				break
			}
		}
		if !success {
			return moxierun.Clone(Event{}), fmt.Errorf(moxierun.Lit("broken trace: failed to advance: frontier:\n[gen=%d]\n\n%s\n%s\n"), r.gen.gen, dumpFrontier(r.frontier), dumpOrdering(&r.order))
		}
	}

	fev, fok := r.order.Next()
	_ = fev
	_ = fok
	if !fok {
		moxierun.Fatal(moxierun.Lit("invariant violation: advance successful, but queue is empty"))
	}
	return moxierun.Clone(fev), nil
}

func finishReadEvent(ep *Event, errp *error, r *Reader) {
	if *errp != nil {
		return
	}
	if verr := ep.validateTableIDs(); verr != nil {
		*errp = verr
		return
	}
	if ep.base.time <= r.lastTs {
		ep.base.time = r.lastTs + 1
	}
	r.lastTs = ep.base.time
}

func (r *Reader) addToFrontier(m ThreadID) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Reader).addToFrontier called on nil"))
	}
	batches := r.gen.batches[m]
	_ = batches
	bc := &batchCursor{m: m}
	_ = bc
	okay, rerr2 := bc.nextEvent(batches, r.gen.freq)
	_ = okay
	_ = rerr2
	if rerr2 != nil {
		return rerr2
	}
	if !okay {

		return nil
	}
	r.frontier = heapInsert(r.frontier, bc)
	return nil
}

func (r *Reader) tryAdvance(i int32) (ok bool, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Reader).tryAdvance called on nil"))
	}
	bc := r.frontier[i]
	_ = bc
	adv, aerr := r.order.Advance(&bc.ev, r.gen.evTable, bc.m, r.gen.gen)
	_ = adv
	_ = aerr
	if !adv || aerr != nil {
		return adv, aerr
	}

	okay, rerr2 := bc.nextEvent(r.gen.batches[bc.m], r.gen.freq)
	_ = okay
	_ = rerr2
	if rerr2 != nil {
		return false, rerr2
	}
	if okay {

		heapUpdate(r.frontier, i)
	} else {

		r.frontier = heapRemove(r.frontier, i)
	}
	return true, nil
}

func batchCursorCompare(a *batchCursor, b *batchCursor) (out int32) {
	return a.compare(b)
}

func dumpFrontier(frontier []*batchCursor) (out []byte) {
	var sb bytes.Buffer
	_ = sb
	for _, bc := range frontier {
		_ = bc
		spec := tracev2.Specs()[bc.ev.typ]
		_ = spec
		fmt.Fprintf(&sb, moxierun.Lit("M %d [%s time=%d"), bc.m, spec.Name, bc.ev.time)
		for __moxie_i, arg := range moxierun.Reslice(spec.Args, int32(1), int32(len(spec.Args))) {
			_ = __moxie_i
			_ = arg
			var i int32 = int32(__moxie_i)
			_ = i
			fmt.Fprintf(&sb, moxierun.Lit(" %s=%d"), arg, bc.ev.args[i])
		}
		fmt.Fprintf(&sb, moxierun.Lit("]\n"))
	}
	return []byte(sb.String())
}

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}
