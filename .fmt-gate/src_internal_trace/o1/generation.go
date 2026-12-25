package trace

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/cmp"
	"moxieout/encoding/binary"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/slices"
	"moxieout/time"

	"moxieout/internal/trace/tracev2"
	"moxieout/internal/trace/version"
)

type generation struct {
	gen        uint64
	batches    map[ThreadID][]batch
	batchMs    []ThreadID
	cpuSamples []cpuSample
	minTs      timestamp
	*evTable
}

type spilledBatch struct {
	gen uint64
	*batch
}

func readGeneration(r *bufio.Reader, spill *spilledBatch, ver version.Version) (out *generation, next *spilledBatch, rerr error) {
	g := &generation{evTable: &evTable{pcs: map[uint64]frame{}}, batches: map[ThreadID][]batch{}}
	_ = g

	if spill != nil {
		g.gen = spill.gen
		g.minTs = spill.batch.time
		if err := processBatch(g, *spill.batch, ver); err != nil {
			return nil, nil, err
		}
		spill = nil
	}

	var spillErr error
	_ = spillErr
	for {
		b, gen, err := readBatch(r)
		_ = b
		_ = gen
		_ = err
		if err == io.EOF {
			break
		}
		if err != nil {
			if g.gen != 0 {

				spillErr = err
				break
			}
			return nil, nil, err
		}
		if gen == 0 {

			return nil, nil, fmt.Errorf(moxierun.Lit("invalid generation number %d"), gen)
		}
		if g.gen == 0 {

			g.gen = gen
		}
		if gen == g.gen+1 {

			spill = &spilledBatch{gen: gen, batch: &b}
			break
		}
		if gen != g.gen {

			return nil, nil, fmt.Errorf(moxierun.Lit("generations out of order"))
		}
		if g.minTs == 0 || b.time < g.minTs {
			g.minTs = b.time
		}
		if perr := processBatch(g, b, ver); perr != nil {
			return nil, nil, perr
		}
	}

	if g.freq == 0 {
		return nil, nil, fmt.Errorf(moxierun.Lit("no frequency event found"))
	}
	if ver >= version.Go125 && !g.hasClockSnapshot {
		return nil, nil, fmt.Errorf(moxierun.Lit("no clock snapshot event found"))
	}

	g.stacks.compactify()
	g.strings.compactify()

	if err := validateStackStrings(&g.stacks, &g.strings, g.pcs); err != nil {
		return nil, nil, err
	}

	for __moxie_i := range g.cpuSamples {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		s := &g.cpuSamples[i]
		_ = s
		s.time = g.freq.mul(timestamp(s.time))
	}

	slices.SortFunc(g.cpuSamples, func(a cpuSample, b cpuSample) int32 {
		return cmp.Compare(a.time, b.time)
	})
	return g, spill, spillErr
}

func processBatch(g *generation, b batch, ver version.Version) (rerr error) {
	switch {
	case b.isStringsBatch():
		if err := addStrings(&g.strings, b); err != nil {
			return err
		}
	case b.isStacksBatch():
		if err := addStacks(&g.stacks, g.pcs, b); err != nil {
			return err
		}
	case b.isCPUSamplesBatch():
		samples, err := addCPUSamples(g.cpuSamples, b)
		if err != nil {
			return err
		}
		g.cpuSamples = samples
	case b.isSyncBatch(ver):
		if err := setSyncBatch(&g.sync, b, ver); err != nil {
			return err
		}
	case b.exp != tracev2.NoExperiment:
		if g.expBatches == nil {
			g.expBatches = map[tracev2.Experiment][]ExperimentalBatch{}
		}
		if err := addExperimentalBatch(g.expBatches, b); err != nil {
			return err
		}
	default:
		if _, ok := g.batches[b.m]; !ok {
			g.batchMs = moxierun.Push(g.batchMs, b.m)
		}
		g.batches[b.m] = moxierun.Push(g.batches[b.m], b)
	}
	return nil
}

func validateStackStrings(stacks *dataTable[stackID, stack], strings *dataTable[stringID, string], frames map[uint64]frame) (rerr error) {
	for __moxie_i, stk := range stacks.dense {
		_ = __moxie_i
		_ = stk
		var id int32 = int32(__moxie_i)
		_ = id
		if stacks.present[id/8]&(uint8(1)<<(id%8)) == 0 {
			continue
		}
		if err := validateStack(stk, stackID(id), strings, frames); err != nil {
			return err
		}
	}
	if stacks.sparse != nil {
		for _, id := range moxierun.SortedKeys(stacks.sparse) {
			_ = id
			stk := stacks.sparse[id]
			_ = stk
			if err := validateStack(stk, id, strings, frames); err != nil {
				return err
			}
		}

	}
	return nil
}

func validateStack(stk stack, id stackID, strings *dataTable[stringID, string], frames map[uint64]frame) (rerr error) {
	for _, pc := range stk.pcs {
		_ = pc
		fr, ok := frames[pc]
		_ = fr
		_ = ok
		if !ok {
			return fmt.Errorf(moxierun.Lit("found unknown pc %x for stack %d"), pc, id)
		}
		_, ok = strings.get(fr.funcID)
		if !ok {
			return fmt.Errorf(moxierun.Lit("found invalid func string ID %d for stack %d"), fr.funcID, id)
		}
		_, ok = strings.get(fr.fileID)
		if !ok {
			return fmt.Errorf(moxierun.Lit("found invalid file string ID %d for stack %d"), fr.fileID, id)
		}
	}
	return nil
}

func addStrings(stringTable *dataTable[stringID, string], b batch) (rerr error) {
	if !b.isStringsBatch() {
		return fmt.Errorf(moxierun.Lit("internal error: addStrings called on non-string batch"))
	}
	r := bytes.NewReader(b.data)
	_ = r
	hdr, herr := r.ReadByte()
	_ = hdr
	_ = herr
	if herr != nil || tracev2.EventType(hdr) != tracev2.EvStrings {
		return fmt.Errorf(moxierun.Lit("missing strings batch header"))
	}
	var sb bytes.Buffer
	_ = sb
	for r.Len() != 0 {

		ev, err := r.ReadByte()
		_ = ev
		_ = err
		if err != nil {
			return err
		}
		if tracev2.EventType(ev) != tracev2.EvString {
			return fmt.Errorf(moxierun.Lit("expected string event, got %d"), ev)
		}

		id, err := binary.ReadUvarint(r)
		_ = id
		_ = err
		if err != nil {
			return err
		}

		strLen, err := binary.ReadUvarint(r)
		_ = strLen
		_ = err
		if err != nil {
			return err
		}
		if strLen > uint64(tracev2.MaxEventTrailerDataSize) {
			return fmt.Errorf(moxierun.Lit("invalid string size %d, maximum is %d"), strLen, tracev2.MaxEventTrailerDataSize)
		}

		n, err := io.CopyN(&sb, r, int64(strLen))
		_ = n
		_ = err
		if n != int64(strLen) {
			return fmt.Errorf(moxierun.Lit("failed to read full string: read %d but wanted %d"), n, strLen)
		}
		if err != nil {
			return fmt.Errorf(moxierun.Lit("copying string data: %w"), err)
		}

		s := sb.String()
		_ = s
		sb.Reset()
		if ierr := stringTable.insert(stringID(id), s); ierr != nil {
			return ierr
		}
	}
	return nil
}

func addStacks(stackTable *dataTable[stackID, stack], pcs map[uint64]frame, b batch) (rerr error) {
	if !b.isStacksBatch() {
		return fmt.Errorf(moxierun.Lit("internal error: addStacks called on non-stacks batch"))
	}
	r := bytes.NewReader(b.data)
	_ = r
	hdr, herr := r.ReadByte()
	_ = hdr
	_ = herr
	if herr != nil || tracev2.EventType(hdr) != tracev2.EvStacks {
		return fmt.Errorf(moxierun.Lit("missing stacks batch header"))
	}
	for r.Len() != 0 {

		ev, qerr := r.ReadByte()
		_ = ev
		_ = qerr
		if qerr != nil {
			return qerr
		}
		if tracev2.EventType(ev) != tracev2.EvStack {
			return fmt.Errorf(moxierun.Lit("expected stack event, got %d"), ev)
		}

		id, qerr := binary.ReadUvarint(r)
		_ = id
		_ = qerr
		if qerr != nil {
			return qerr
		}

		nFrames, qerr := binary.ReadUvarint(r)
		_ = nFrames
		_ = qerr
		if qerr != nil {
			return qerr
		}
		if nFrames > uint64(tracev2.MaxFramesPerStack) {
			return fmt.Errorf(moxierun.Lit("invalid stack size %d, maximum is %d"), nFrames, tracev2.MaxFramesPerStack)
		}

		frames := make([]uint64, 0, nFrames)
		_ = frames
		for i := uint64(0); i < nFrames; i++ {

			pc, err := binary.ReadUvarint(r)
			_ = pc
			_ = err
			if err != nil {
				return fmt.Errorf(moxierun.Lit("reading frame %d's PC for stack %d: %w"), i+1, id, err)
			}
			funcID, err := binary.ReadUvarint(r)
			_ = funcID
			_ = err
			if err != nil {
				return fmt.Errorf(moxierun.Lit("reading frame %d's funcID for stack %d: %w"), i+1, id, err)
			}
			fileID, err := binary.ReadUvarint(r)
			_ = fileID
			_ = err
			if err != nil {
				return fmt.Errorf(moxierun.Lit("reading frame %d's fileID for stack %d: %w"), i+1, id, err)
			}
			line, err := binary.ReadUvarint(r)
			_ = line
			_ = err
			if err != nil {
				return fmt.Errorf(moxierun.Lit("reading frame %d's line for stack %d: %w"), i+1, id, err)
			}
			frames = moxierun.Push(frames, pc)
			if _, ok := pcs[pc]; !ok {
				pcs[pc] = frame{pc: pc, funcID: stringID(funcID), fileID: stringID(fileID), line: line}
			}
		}

		if err := stackTable.insert(stackID(id), stack{pcs: frames}); err != nil {
			return err
		}
	}
	return nil
}

func addCPUSamples(samples []cpuSample, b batch) (out []cpuSample, rerr error) {
	if !b.isCPUSamplesBatch() {
		return nil, fmt.Errorf(moxierun.Lit("internal error: addCPUSamples called on non-CPU-sample batch"))
	}
	r := bytes.NewReader(b.data)
	_ = r
	hdr, herr := r.ReadByte()
	_ = hdr
	_ = herr
	if herr != nil || tracev2.EventType(hdr) != tracev2.EvCPUSamples {
		return nil, fmt.Errorf(moxierun.Lit("missing CPU samples batch header"))
	}
	for r.Len() != 0 {

		ev, err := r.ReadByte()
		_ = ev
		_ = err
		if err != nil {
			return nil, err
		}
		if tracev2.EventType(ev) != tracev2.EvCPUSample {
			return nil, fmt.Errorf(moxierun.Lit("expected CPU sample event, got %d"), ev)
		}

		ts, err := binary.ReadUvarint(r)
		_ = ts
		_ = err
		if err != nil {
			return nil, err
		}

		m, err := binary.ReadUvarint(r)
		_ = m
		_ = err
		if err != nil {
			return nil, err
		}
		mid := ThreadID(m)
		_ = mid

		p, err := binary.ReadUvarint(r)
		_ = p
		_ = err
		if err != nil {
			return nil, err
		}
		pid := ProcID(p)
		_ = pid

		g, err := binary.ReadUvarint(r)
		_ = g
		_ = err
		if err != nil {
			return nil, err
		}
		goid := GoID(g)
		_ = goid
		if g == 0 {
			goid = NoGoroutine
		}

		s, err := binary.ReadUvarint(r)
		_ = s
		_ = err
		if err != nil {
			return nil, err
		}

		samples = moxierun.Push(samples, cpuSample{schedCtx: schedCtx{M: mid, P: pid, G: goid}, time: Time(ts), stack: stackID(s)})

	}
	return moxierun.Clone(samples), nil
}

type sync struct {
	freq             frequency
	hasClockSnapshot bool
	snapTime         timestamp
	snapMono         uint64
	snapWall         time.Time
}

func setSyncBatch(s *sync, b batch, ver version.Version) (rerr error) {
	if !b.isSyncBatch(ver) {
		return fmt.Errorf(moxierun.Lit("internal error: setSyncBatch called on non-sync batch"))
	}
	r := bytes.NewReader(b.data)
	_ = r
	if ver >= version.Go125 {
		hdr, herr := r.ReadByte()
		_ = hdr
		_ = herr
		if herr != nil || tracev2.EventType(hdr) != tracev2.EvSync {
			return fmt.Errorf(moxierun.Lit("missing sync batch header"))
		}
	}
	lastTs := b.time
	_ = lastTs
	for r.Len() != 0 {

		ev, qerr := r.ReadByte()
		_ = ev
		_ = qerr
		if qerr != nil {
			return qerr
		}
		et := tracev2.EventType(ev)
		_ = et
		switch {
		case et == tracev2.EvFrequency:
			if s.freq != 0 {
				return fmt.Errorf(moxierun.Lit("found multiple frequency events"))
			}

			f, err := binary.ReadUvarint(r)
			if err != nil {
				return err
			}

			s.freq = frequency(1.0 / (float64(f) / 1e9))
		case et == tracev2.EvClockSnapshot && ver >= version.Go125:
			if s.hasClockSnapshot {
				return fmt.Errorf(moxierun.Lit("found multiple clock snapshot events"))
			}
			s.hasClockSnapshot = true

			tdiff, err := binary.ReadUvarint(r)
			if err != nil {
				return err
			}
			lastTs += timestamp(tdiff)
			s.snapTime = lastTs
			mono, err := binary.ReadUvarint(r)
			if err != nil {
				return err
			}
			s.snapMono = mono
			sec, err := binary.ReadUvarint(r)
			if err != nil {
				return err
			}
			nsec, err := binary.ReadUvarint(r)
			if err != nil {
				return err
			}

			s.snapWall = time.Unix(int64(sec), int64(nsec))
		default:
			return fmt.Errorf(moxierun.Lit("expected frequency or clock snapshot event, got %d"), ev)
		}
	}
	return nil
}

func addExperimentalBatch(expBatches map[tracev2.Experiment][]ExperimentalBatch, b batch) (rerr error) {
	if b.exp == tracev2.NoExperiment {
		return fmt.Errorf(moxierun.Lit("internal error: addExperimentalBatch called on non-experimental batch"))
	}
	expBatches[b.exp] = moxierun.Push(expBatches[b.exp], ExperimentalBatch{Thread: b.m, Data: b.data})
	return nil
}

//mxtogo:generated stringer
func (v generation) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v spilledBatch) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sync) String() string {
	return string(moxierun.Render(v))
}
