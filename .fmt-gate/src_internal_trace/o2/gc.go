package trace

import (
	"moxieout/bytes"
	"moxieout/math"
	"moxieout/moxierun"
	"moxieout/slices"
	"moxieout/time"
)

type MutatorUtil struct {
	Time int64
	Util float64
}

type UtilFlags int32

const (
	UtilSTW UtilFlags = 1 << 0

	UtilBackground = UtilFlags(1 << 1)

	UtilAssist = UtilFlags(1 << 2)

	UtilSweep = UtilFlags(1 << 3)

	UtilPerProc = UtilFlags(1 << 4)
)

func MutatorUtilizationV2(events []Event, flags UtilFlags) (utils [][]MutatorUtil) {

	type perP struct {
		gc     int32
		series int32
	}

	type procsCount struct {
		time int64
		n    int32
	}

	out := [][]MutatorUtil{}
	_ = out
	var stw int32 = 0
	_ = stw
	ps := []perP{}
	_ = ps
	inGC := map[GoID]bool{}
	_ = inGC
	states := map[GoID]GoState{}
	_ = states
	bgMark := map[GoID]bool{}
	_ = bgMark
	procs := []procsCount{}
	_ = procs
	var nSync int32 = 0
	_ = nSync

	var lastEv *Event
	_ = lastEv
	for __moxie_i := range events {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		ev := &events[i]
		_ = ev
		lastEv = ev

		switch ev.Kind() {
		case EventSync:
			nSync = ev.Sync().N
		case EventMetric:
			m := ev.Metric()
			if !bytes.Equal(m.Name, moxierun.Lit("/sched/gomaxprocs:threads")) {
				break
			}
			gomaxprocs := int32(m.Value.Uint64())
			if int32(len(ps)) > gomaxprocs {
				if flags&UtilPerProc != 0 {

					for _, p := range moxierun.Reslice(ps, int32(gomaxprocs), int32(len(ps))) {
						_ = p
						out[p.series] = addUtil(out[p.series], MutatorUtil{int64(ev.Time()), 0})
					}
				}
				ps = moxierun.Resize(ps, gomaxprocs)
			}
			for int32(len(ps)) < gomaxprocs {
				var series int32 = 0
				_ = series
				if flags&UtilPerProc != 0 || int32(len(out)) == 0 {
					series = int32(len(out))
					out = moxierun.Push(out, []MutatorUtil{{int64(ev.Time()), 1}})
				}
				ps = moxierun.Push(ps, perP{series: series})
			}
			if int32(len(procs)) == 0 || gomaxprocs != procs[int32(len(procs))-1].n {
				procs = moxierun.Push(procs, procsCount{time: int64(ev.Time()), n: gomaxprocs})
			}
		}
		if int32(len(ps)) == 0 {

			continue
		}
		switch ev.Kind() {
		case EventRangeActive:
			if nSync > 1 {

				break
			}

			r := ev.Range()
			switch {
			case flags&UtilAssist != 0 && isGCMarkAssist(r):
				gst := states[ev.Goroutine()]
				if gst.Executing() {

					if flags&UtilPerProc == 0 {
						var (
							mi int32 = int32(0)
							pi int32 = int32(0)
						)
						_ = mi
						_ = pi
						for mi < int32(len(out[0])) {
							if pi < int32(len(procs))-1 && procs[pi+1].time < out[0][mi].Time {
								pi++
								continue
							}
							out[0][mi].Util -= float64(1) / float64(procs[pi].n)
							if out[0][mi].Util < 0 {
								out[0][mi].Util = 0
							}
							mi++
						}
					}
				}
			case flags&UtilSweep != 0 && isGCSweep(r):

				if flags&UtilPerProc != 0 {
					break
				}
				var (
					mi int32 = int32(0)
					pi int32 = int32(0)
				)
				for mi < int32(len(out[0])) {
					if pi < int32(len(procs))-1 && procs[pi+1].time < out[0][mi].Time {
						pi++
						continue
					}
					out[0][mi].Util -= float64(1) / float64(procs[pi].n)
					if out[0][mi].Util < 0 {
						out[0][mi].Util = 0
					}
					mi++
				}
			}

			if flags&UtilSTW != 0 && isGCSTW(r) {
				stw++
			} else if flags&UtilSweep != 0 && isGCSweep(r) {
				ps[ev.Proc()].gc++
			} else if flags&UtilAssist != 0 && isGCMarkAssist(r) {
				ps[ev.Proc()].gc++
				if g := r.Scope.Goroutine(); g != NoGoroutine {
					inGC[g] = true
				}
			}
		case EventRangeBegin:
			r := ev.Range()
			if flags&UtilSTW != 0 && isGCSTW(r) {
				stw++
			} else if flags&UtilSweep != 0 && isGCSweep(r) {
				ps[ev.Proc()].gc++
			} else if flags&UtilAssist != 0 && isGCMarkAssist(r) {
				ps[ev.Proc()].gc++
				if g := r.Scope.Goroutine(); g != NoGoroutine {
					inGC[g] = true
				}
			}
		case EventRangeEnd:
			r := ev.Range()
			if flags&UtilSTW != 0 && isGCSTW(r) {
				stw--
			} else if flags&UtilSweep != 0 && isGCSweep(r) {
				ps[ev.Proc()].gc--
			} else if flags&UtilAssist != 0 && isGCMarkAssist(r) {
				ps[ev.Proc()].gc--
				if g := r.Scope.Goroutine(); g != NoGoroutine {
					delete(inGC, g)
				}
			}
		case EventStateTransition:
			st := ev.StateTransition()
			if st.Resource.Kind != ResourceGoroutine {
				break
			}
			old, new := st.Goroutine()
			g := st.Resource.Goroutine()
			if inGC[g] || bgMark[g] {
				if !old.Executing() && new.Executing() {

					ps[ev.Proc()].gc++
				} else if old.Executing() && !new.Executing() {

					ps[ev.Proc()].gc--
				}
			}
			states[g] = new
		case EventLabel:
			l := ev.Label()
			if flags&UtilBackground != 0 && bytes.HasPrefix(l.Label, moxierun.Lit("GC ")) && !moxierun.BytesEqual(l.Label, moxierun.Lit("GC (idle)")) {

				if !(flags&UtilPerProc != 0 && moxierun.BytesEqual(l.Label, moxierun.Lit("GC (dedicated)"))) {
					bgMark[ev.Goroutine()] = true
					ps[ev.Proc()].gc++
				}
			}
		}
		if flags&UtilPerProc == 0 {

			if int32(len(ps)) == 0 {
				continue
			}
			var gcPs int32 = 0
			_ = gcPs
			if stw > 0 {
				gcPs = int32(len(ps))
			} else {
				for __moxie_i := range ps {
					_ = __moxie_i
					var j int32 = int32(__moxie_i)
					_ = j
					if ps[j].gc > 0 {
						gcPs++
					}
				}
			}
			mu := MutatorUtil{int64(ev.Time()), 1 - float64(gcPs)/float64(int32(len(ps)))}
			_ = mu

			out[0] = addUtil(out[0], mu)
		} else {

			for __moxie_i := range ps {
				_ = __moxie_i
				var j int32 = int32(__moxie_i)
				_ = j
				p := &ps[j]
				_ = p
				util := 1.0
				_ = util
				if stw > 0 || p.gc > 0 {
					util = 0.0
				}
				out[p.series] = addUtil(out[p.series], MutatorUtil{int64(ev.Time()), util})
			}
		}
	}

	if lastEv == nil {
		return nil
	}

	fmu := MutatorUtil{int64(lastEv.Time()), 0}
	_ = fmu
	for __moxie_i := range ps {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		out[ps[i].series] = addUtil(out[ps[i].series], fmu)
	}
	return out
}

func addUtil(util []MutatorUtil, mu MutatorUtil) (out []MutatorUtil) {
	if int32(len(util)) > 0 {
		if mu.Util == util[int32(len(util))-1].Util {

			return util
		}
		if mu.Time == util[int32(len(util))-1].Time {

			if mu.Util < util[int32(len(util))-1].Util {
				util[int32(len(util))-1] = mu
			}
			return util
		}
	}
	return moxierun.Push(util, mu)
}

type totalUtil float64

func totalUtilOf(meanUtil float64, dur int64) (out totalUtil) {
	return totalUtil(meanUtil * float64(dur))
}

func (u totalUtil) mean(dur time.Duration) (out float64) {
	return float64(u) / float64(dur)
}

type MMUCurve struct {
	series []mmuSeries
}

type mmuSeries struct {
	util    []MutatorUtil
	sums    []totalUtil
	bands   []mmuBand
	bandDur int64
}

type mmuBand struct {
	minUtil    float64
	cumUtil    totalUtil
	integrator integrator
}

func NewMMUCurve(utils [][]MutatorUtil) (out *MMUCurve) {
	series := make([]mmuSeries, int32(len(utils)))
	_ = series
	for __moxie_i, util := range utils {
		_ = __moxie_i
		_ = util
		var i int32 = int32(__moxie_i)
		_ = i
		series[i] = newMMUSeries(util)
	}
	return &MMUCurve{series}
}

var bandsPerSeries int32 = 1000

func newMMUSeries(util []MutatorUtil) (out mmuSeries) {

	sums := make([]totalUtil, int32(len(util)))
	_ = sums
	var prev MutatorUtil
	_ = prev
	var sum totalUtil
	_ = sum
	for __moxie_i, u := range util {
		_ = __moxie_i
		_ = u
		var j int32 = int32(__moxie_i)
		_ = j
		sum += totalUtilOf(prev.Util, u.Time-prev.Time)
		sums[j] = sum
		prev = u
	}
	var numBands int32 = bandsPerSeries
	_ = numBands
	if numBands > int32(len(util)) {

		numBands = int32(len(util))
	}
	dur := util[int32(len(util))-1].Time - util[0].Time
	_ = dur
	bandDur := (dur + int64(numBands) - 1) / int64(numBands)
	_ = bandDur
	if bandDur < 1 {
		bandDur = 1
	}

	bands := make([]mmuBand, numBands+1)
	_ = bands
	s := mmuSeries{util, sums, bands, bandDur}
	_ = s
	leftSum := integrator{&s, 0}
	_ = leftSum
	for __moxie_i := range bands {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		startTime, endTime := s.bandTime(i)
		_ = startTime
		_ = endTime
		cumUtil := leftSum.advance(startTime)
		_ = cumUtil
		predIdx := leftSum.pos
		_ = predIdx
		minUtil := 1.0
		_ = minUtil
		for k := predIdx; k < int32(len(util)) && util[k].Time < endTime; k++ {
			minUtil = math.Min(minUtil, util[k].Util)
		}
		bands[i] = mmuBand{minUtil, cumUtil, leftSum}
	}
	return s
}

func (s *mmuSeries) bandTime(i int32) (start int64, end int64) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*mmuSeries).bandTime called on nil"))
	}
	start = int64(i)*s.bandDur + s.util[0].Time
	end = start + s.bandDur
	return start, end
}

type bandUtil struct {
	series    int32
	i         int32
	utilBound float64
}

func bandUtilHeapInit(h []bandUtil) {
	for i := int32(int32(len(h)))/2 - 1; i >= 0; i-- {
		bandUtilHeapDown(h, i, int32(int32(len(h))))
	}
}

func bandUtilHeapPop(h []bandUtil) (out []bandUtil) {
	n := int32(int32(len(h))) - 1
	_ = n
	h[0], h[n] = h[n], h[0]
	bandUtilHeapDown(h, 0, n)
	return moxierun.Reslice(h, int32(0), int32(n))
}

func bandUtilHeapDown(h []bandUtil, i0 int32, n int32) (moved bool) {
	i := i0
	_ = i
	for {
		j1 := 2*i + 1
		_ = j1
		if j1 >= n || j1 < 0 {
			break
		}
		j := j1
		_ = j
		if j2 := j1 + 1; j2 < n && h[j2].utilBound < h[j1].utilBound {
			j = j2
		}
		if h[j].utilBound >= h[i].utilBound {
			break
		}
		h[i], h[j] = h[j], h[i]
		i = j
	}
	return i > i0
}

type UtilWindow struct {
	Time        int64
	MutatorUtil float64
}

func utilWindowLess(a UtilWindow, b UtilWindow) (ok bool) {
	if a.MutatorUtil != b.MutatorUtil {
		return a.MutatorUtil > b.MutatorUtil
	}
	return a.Time > b.Time
}

func utilWindowRevCmp(a UtilWindow, b UtilWindow) (out int32) {
	if utilWindowLess(b, a) {
		return -1
	}
	if utilWindowLess(a, b) {
		return 1
	}
	return 0
}

func utilHeapDown(h []UtilWindow, i0 int32, n int32) (moved bool) {
	i := i0
	_ = i
	for {
		j1 := 2*i + 1
		_ = j1
		if j1 >= n || j1 < 0 {
			break
		}
		j := j1
		_ = j
		if j2 := j1 + 1; j2 < n && utilWindowLess(h[j2], h[j1]) {
			j = j2
		}
		if !utilWindowLess(h[j], h[i]) {
			break
		}
		h[i], h[j] = h[j], h[i]
		i = j
	}
	return i > i0
}

func utilHeapUp(h []UtilWindow, j int32) {
	for j > 0 {
		i := (j - 1) / 2
		_ = i
		if !utilWindowLess(h[j], h[i]) {
			break
		}
		h[i], h[j] = h[j], h[i]
		j = i
	}
}

func utilHeapPush(h []UtilWindow, x UtilWindow) (out []UtilWindow) {
	out = moxierun.Push(h, x)
	utilHeapUp(out, int32(int32(len(out))-1))
	return out
}

func utilHeapPop(h []UtilWindow) (out []UtilWindow) {
	n := int32(int32(len(h))) - 1
	_ = n
	h[0], h[n] = h[n], h[0]
	utilHeapDown(h, 0, n)
	return moxierun.Reslice(h, int32(0), int32(n))
}

func utilHeapRemove(h []UtilWindow, i int32) (out []UtilWindow) {
	n := int32(int32(len(h))) - 1
	_ = n
	if n != i {
		h[i], h[n] = h[n], h[i]
		if !utilHeapDown(h, i, n) {
			utilHeapUp(h, i)
		}
	}
	return moxierun.Reslice(h, int32(0), int32(n))
}

type accumulator struct {
	mmu         float64
	bound       float64
	nWorst      int32
	wHeap       []UtilWindow
	mud         *mud
	preciseMass float64
	lastTime    int64
	lastMU      float64
}

func (acc *accumulator) resetTime() {
	if acc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*accumulator).resetTime called on nil"))
	}

	acc.lastTime = math.MaxInt64
}

func (acc *accumulator) addMU(ts int64, mu float64, window time.Duration) (done bool) {
	if acc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*accumulator).addMU called on nil"))
	}
	if mu < acc.mmu {
		acc.mmu = mu
	}
	acc.bound = acc.mmu
	if acc.nWorst == 0 {

		return mu == 0
	}

	if int32(len(acc.wHeap)) < acc.nWorst || mu < acc.wHeap[0].MutatorUtil {

		for __moxie_i, ui := range acc.wHeap {
			_ = __moxie_i
			_ = ui
			var i int32 = int32(__moxie_i)
			_ = i
			if ts+int64(window) > ui.Time && ui.Time+int64(window) > ts {
				if ui.MutatorUtil <= mu {

					goto keep
				} else {

					acc.wHeap = utilHeapRemove(acc.wHeap, i)
					break
				}
			}
		}
		acc.wHeap = utilHeapPush(acc.wHeap, UtilWindow{ts, mu})
		if int32(len(acc.wHeap)) > acc.nWorst {
			acc.wHeap = utilHeapPop(acc.wHeap)
		}
	keep:
	}
	if int32(len(acc.wHeap)) < acc.nWorst {

		acc.bound = 1.0
	} else {

		acc.bound = math.Max(acc.bound, acc.wHeap[0].MutatorUtil)
	}
	if acc.mud != nil {
		if acc.lastTime != math.MaxInt64 {

			acc.mud.add(acc.lastMU, mu, float64(ts-acc.lastTime))
		}
		acc.lastTime, acc.lastMU = ts, mu
		if _, mudBound, ok := acc.mud.approxInvCumulativeSum(); ok {
			acc.bound = math.Max(acc.bound, mudBound)
		} else {

			acc.bound = 1
		}

		return false
	}

	return int32(len(acc.wHeap)) == acc.nWorst && acc.wHeap[0].MutatorUtil == 0
}

func (c *MMUCurve) MMU(window time.Duration) (mmu float64) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*MMUCurve).MMU called on nil"))
	}
	acc := accumulator{mmu: 1.0, bound: 1.0}
	_ = acc
	c.mmu(window, &acc)
	return acc.mmu
}

func (c *MMUCurve) Examples(window time.Duration, n int32) (worst []UtilWindow) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*MMUCurve).Examples called on nil"))
	}
	acc := accumulator{mmu: 1.0, bound: 1.0, nWorst: n}
	_ = acc
	c.mmu(window, &acc)
	slices.SortFunc(acc.wHeap, utilWindowRevCmp)
	return acc.wHeap
}

func (c *MMUCurve) MUD(window time.Duration, quantiles []float64) (qs []float64) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*MMUCurve).MUD called on nil"))
	}
	if int32(len(quantiles)) == 0 {
		return []float64{}
	}

	maxQ := quantiles[0]
	_ = maxQ
	for _, q := range quantiles {
		_ = q
		if q > maxQ {
			maxQ = q
		}
	}

	var duration int64
	_ = duration
	for _, s := range c.series {
		_ = s
		duration1 := s.util[int32(len(s.util))-1].Time - s.util[0].Time
		_ = duration1
		if duration1 >= int64(window) {
			duration += duration1 - int64(window)
		}
	}
	qMass := float64(duration) * maxQ
	_ = qMass

	acc := accumulator{mmu: 1.0, bound: 1.0, preciseMass: qMass, mud: &mud{hist: make([]float64, mudDegree)}}
	_ = acc
	acc.mud.setTrackMass(qMass)
	c.mmu(window, &acc)

	out := make([]float64, int32(len(quantiles)))
	_ = out
	for __moxie_i := range out {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		mu, _ := acc.mud.invCumulativeSum(float64(duration) * quantiles[i])
		_ = mu
		if math.IsNaN(mu) {

			mu = acc.mmu
		}
		out[i] = mu
	}
	return out
}

func (c *MMUCurve) mmu(window time.Duration, acc *accumulator) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*MMUCurve).mmu called on nil"))
	}
	if window <= 0 {
		acc.mmu = 0
		return
	}
	var bandU []bandUtil
	_ = bandU
	windows := make([]time.Duration, int32(len(c.series)))
	_ = windows
	for __moxie_i, s := range c.series {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		windows[i] = window
		if bandMax := time.Duration(s.util[int32(len(s.util))-1].Time - s.util[0].Time); window > bandMax {
			windows[i] = bandMax
		}
		bandU1 := s.mkBandUtil(i, windows[i])
		_ = bandU1
		if bandU == nil {
			bandU = bandU1
		} else {
			bandU = moxierun.Push(bandU, bandU1...)
		}
	}

	bandUtilHeapInit(bandU)

	for int32(len(bandU)) > 0 && bandU[0].utilBound < acc.bound {
		i := bandU[0].series
		_ = i
		c.series[i].bandMMU(bandU[0].i, windows[i], acc)
		bandU = bandUtilHeapPop(bandU)
	}
}

func (c *mmuSeries) mkBandUtil(series int32, window time.Duration) (out []bandUtil) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*mmuSeries).mkBandUtil called on nil"))
	}

	minBands := int32((int64(window) + c.bandDur - 1) / c.bandDur)
	_ = minBands
	maxBands := int32((int64(window) + 2*(c.bandDur-1)) / c.bandDur)
	_ = maxBands
	if window > 1 && maxBands < 2 {
		moxierun.Fatal(moxierun.Lit("maxBands < 2"))
	}
	tailDur := int64(window) % c.bandDur
	_ = tailDur
	var nUtil int32 = int32(len(c.bands)) - maxBands + 1
	_ = nUtil
	if nUtil < 0 {
		nUtil = 0
	}
	bandU := make([]bandUtil, nUtil)
	_ = bandU
	for __moxie_i := range bandU {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i

		var util totalUtil
		_ = util

		l := c.bands[i].minUtil
		_ = l
		r1 := c.bands[i+minBands-1].minUtil
		_ = r1
		r2 := c.bands[i+maxBands-1].minUtil
		_ = r2
		minBand := math.Min(l, math.Min(r1, r2))
		_ = minBand

		if minBands == 1 {
			util += totalUtilOf(minBand, int64(window))
		} else {
			util += totalUtilOf(minBand, c.bandDur)
			midBand := 0.0
			_ = midBand
			switch {
			case minBand == l:
				midBand = math.Min(r1, r2)
			case minBand == r1:
				midBand = math.Min(l, r2)
			case minBand == r2:
				midBand = math.Min(l, r1)
			}
			util += totalUtilOf(midBand, tailDur)
		}

		if minBands > 2 {
			util += c.bands[i+minBands-1].cumUtil - c.bands[i+1].cumUtil
		}
		bandU[i] = bandUtil{series, i, util.mean(window)}
	}
	return bandU
}

func (c *mmuSeries) bandMMU(bandIdx int32, window time.Duration, acc *accumulator) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*mmuSeries).bandMMU called on nil"))
	}
	util := c.util
	_ = util

	left := c.bands[bandIdx].integrator
	_ = left
	right := left
	_ = right
	time0, endTime := c.bandTime(bandIdx)
	_ = time0
	_ = endTime
	if utilEnd := util[int32(len(util))-1].Time - int64(window); utilEnd < endTime {
		endTime = utilEnd
	}
	acc.resetTime()
	tcur := time0
	_ = tcur
	for {

		diff := right.advance(tcur+int64(window)) - left.advance(tcur)
		_ = diff
		mu := diff.mean(window)
		_ = mu
		if acc.addMU(tcur, mu, window) {
			break
		}
		if tcur == endTime {
			break
		}

		minTime := tcur + int64((mu-acc.bound)*float64(window))
		_ = minTime

		if t1, t2 := left.next(tcur), right.next(tcur+int64(window))-int64(window); t1 < t2 {
			tcur = t1
		} else {
			tcur = t2
		}
		if tcur < minTime {
			tcur = minTime
		}
		if tcur >= endTime {

			tcur = endTime
		}
	}
}

type integrator struct {
	u   *mmuSeries
	pos int32
}

func (in *integrator) advance(ts int64) (out totalUtil) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*integrator).advance called on nil"))
	}
	util, pos := in.u.util, in.pos
	_ = util
	_ = pos

	var maxSeq int32 = 8
	_ = maxSeq
	if pos+maxSeq < int32(len(util)) && util[pos+maxSeq].Time > ts {

		for pos+1 < int32(len(util)) && util[pos+1].Time <= ts {
			pos++
		}
	} else {
		var (
			l       = pos
			r int32 = int32(int32(len(util)))
		)
		_ = l
		_ = r
		var h int32
		_ = h
		for l < r {
			h = int32(uint32(l+r) >> 1)
			if util[h].Time <= ts {
				l = h + 1
			} else {
				r = h
			}
		}
		pos = l - 1
	}
	in.pos = pos
	var partial totalUtil
	_ = partial
	if ts != util[pos].Time {
		partial = totalUtilOf(util[pos].Util, ts-util[pos].Time)
	}
	return in.u.sums[pos] + partial
}

func (in *integrator) next(ts int64) (out int64) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*integrator).next called on nil"))
	}
	for _, u := range moxierun.Reslice(in.u.util, int32(in.pos), int32(len(in.u.util))) {
		_ = u
		if u.Time > ts {
			return u.Time
		}
	}
	return 1<<63 - 1
}

func isGCSTW(r Range) (okay bool) {
	return bytes.HasPrefix(r.Name, moxierun.Lit("stop-the-world")) && bytes.Contains(r.Name, moxierun.Lit("GC"))
}

func isGCMarkAssist(r Range) (okay bool) {
	return bytes.Equal(r.Name, moxierun.Lit("GC mark assist"))
}

func isGCSweep(r Range) (okay bool) {
	return bytes.Equal(r.Name, moxierun.Lit("GC incremental sweep"))
}

//mxtogo:generated stringer
func (v MutatorUtil) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v MMUCurve) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v mmuSeries) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v mmuBand) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v bandUtil) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v UtilWindow) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v accumulator) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v integrator) String() string {
	return string(moxierun.Render(v))
}
