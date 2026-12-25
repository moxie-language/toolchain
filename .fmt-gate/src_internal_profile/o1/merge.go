package profile

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/sort"
	"moxieout/strconv"
)

func Merge(srcs []*Profile) (out *Profile, rerr error) {
	if int32(len(srcs)) == 0 {
		return nil, fmt.Errorf(moxierun.Lit("no profiles to merge"))
	}
	p, err := combineHeaders(srcs)
	_ = p
	_ = err
	if err != nil {
		return nil, err
	}
	pm := &profileMerger{p: p, samples: moxierun.MapLit[sampleKey, *Sample](), locations: moxierun.MapLit[locationKey, *Location](), functions: moxierun.MapLit[functionKey, *Function](), mappings: moxierun.MapLit[mappingKey, *Mapping]()}
	_ = pm
	for _, src := range srcs {
		_ = src

		pm.locationsByID = map[uint64]*Location{}
		pm.functionsByID = map[uint64]*Function{}
		pm.mappingsByID = map[uint64]mapInfo{}
		if int32(pm.mappings.Len()) == 0 && int32(len(src.Mapping)) > 0 {

			pm.mapMapping(src.Mapping[0])
		}
		for _, s := range src.Sample {
			_ = s
			if !isZeroSample(s) {
				pm.mapSample(s)
			}
		}
	}
	for _, s := range p.Sample {
		_ = s
		if isZeroSample(s) {

			return Merge([]*Profile{p})
		}
	}
	return p, nil
}

func (p *Profile) Normalize(pb *Profile) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).Normalize called on nil"))
	}
	if err := p.compatible(pb); err != nil {
		return err
	}
	baseVals := make([]int64, int32(len(p.SampleType)))
	_ = baseVals
	for _, s := range pb.Sample {
		_ = s
		for __moxie_i, v := range s.Value {
			_ = __moxie_i
			_ = v
			var i int32 = int32(__moxie_i)
			_ = i
			baseVals[i] += v
		}
	}
	srcVals := make([]int64, int32(len(p.SampleType)))
	_ = srcVals
	for _, s := range p.Sample {
		_ = s
		for __moxie_i, v := range s.Value {
			_ = __moxie_i
			_ = v
			var i int32 = int32(__moxie_i)
			_ = i
			srcVals[i] += v
		}
	}
	normScale := make([]float64, int32(len(baseVals)))
	_ = normScale
	for __moxie_i := range baseVals {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if srcVals[i] == 0 {
			normScale[i] = 0.0
		} else {
			normScale[i] = float64(baseVals[i]) / float64(srcVals[i])
		}
	}
	p.ScaleN(normScale)
	return nil
}

func isZeroSample(s *Sample) (zero bool) {
	for _, v := range s.Value {
		_ = v
		if v != 0 {
			return false
		}
	}
	return true
}

type profileMerger struct {
	p             *Profile
	locationsByID map[uint64]*Location
	functionsByID map[uint64]*Function
	mappingsByID  map[uint64]mapInfo
	samples       *moxierun.Map[sampleKey, *Sample]
	locations     *moxierun.Map[locationKey, *Location]
	functions     *moxierun.Map[functionKey, *Function]
	mappings      *moxierun.Map[mappingKey, *Mapping]
}

type mapInfo struct {
	m      *Mapping
	offset int64
}

func (pm *profileMerger) mapSample(src *Sample) (out *Sample) {
	if pm == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*profileMerger).mapSample called on nil"))
	}
	s := &Sample{Location: make([]*Location, int32(len(src.Location))), Value: make([]int64, int32(len(src.Value))), Label: map[string][][]byte{}, NumLabel: map[string][]int64{}, NumUnit: map[string][][]byte{}}
	_ = s
	for __moxie_i, l := range src.Location {
		_ = __moxie_i
		_ = l
		var i int32 = int32(__moxie_i)
		_ = i
		s.Location[i] = pm.mapLocation(l)
	}
	var lvs [][]byte
	_ = lvs
	for _, lk := range moxierun.SortedKeys(src.Label) {
		_ = lk
		lv := src.Label[lk]
		_ = lv
		lvs = make([][]byte, int32(len(lv)))
		copy(lvs, lv)
		s.Label[string(lk)] = lvs
	}

	var u [][]byte
	_ = u
	var nvs []int64
	_ = nvs
	var uvs [][]byte
	_ = uvs
	for _, nk := range moxierun.SortedKeys(src.NumLabel) {
		_ = nk
		nv := src.NumLabel[nk]
		_ = nv
		u = src.NumUnit[string(nk)]
		nvs = make([]int64, int32(len(nv)))
		uvs = make([][]byte, int32(len(u)))
		copy(nvs, nv)
		copy(uvs, u)
		s.NumLabel[string(nk)] = nvs
		s.NumUnit[string(nk)] = uvs
	}

	k := s.key()
	_ = k
	if ss, ok := pm.samples.GetOK(k); ok {
		for __moxie_i, v := range src.Value {
			_ = __moxie_i
			_ = v
			var i int32 = int32(__moxie_i)
			_ = i
			ss.Value[i] += v
		}
		return ss
	}
	copy(s.Value, src.Value)
	pm.samples.Set(k, s)
	pm.p.Sample = moxierun.Push(pm.p.Sample, s)
	return s
}

func (sample *Sample) key() (out sampleKey) {
	if sample == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Sample).key called on nil"))
	}
	ids := make([][]byte, int32(len(sample.Location)))
	_ = ids
	for __moxie_i, l := range sample.Location {
		_ = __moxie_i
		_ = l
		var i int32 = int32(__moxie_i)
		_ = i
		ids[i] = strconv.FormatUint(l.ID, 16)
	}
	labels := make([][]byte, 0, int32(len(sample.Label)))
	_ = labels
	for _, k := range moxierun.SortedKeys(sample.Label) {
		_ = k
		v := sample.Label[k]
		_ = v
		labels = moxierun.Push(labels, fmt.Sprintf(moxierun.Lit("%q%s"), k, labelValuesText(v)))
	}

	sort.Strings(labels)
	numlabels := make([][]byte, 0, int32(len(sample.NumLabel)))
	_ = numlabels
	for _, k := range moxierun.SortedKeys(sample.NumLabel) {
		_ = k
		v := sample.NumLabel[k]
		_ = v
		numlabels = moxierun.Push(numlabels, fmt.Sprintf(moxierun.Lit("%q%s%s"), k, int64sHexText(v), labelValuesText(sample.NumUnit[string(k)])))
	}

	sort.Strings(numlabels)
	return sampleKey{bytes.Join(ids, moxierun.Lit("|")), bytes.Join(labels, moxierun.Lit("")), bytes.Join(numlabels, moxierun.Lit(""))}
}

type sampleKey struct {
	locations []byte
	labels    []byte
	numlabels []byte
}

func (pm *profileMerger) mapLocation(src *Location) (out *Location) {
	if pm == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*profileMerger).mapLocation called on nil"))
	}
	if src == nil {
		return nil
	}
	if lc, ok := pm.locationsByID[src.ID]; ok {
		pm.locationsByID[src.ID] = lc
		return lc
	}
	mi := pm.mapMapping(src.Mapping)
	_ = mi
	l := &Location{ID: uint64(int32(len(pm.p.Location)) + 1), Mapping: mi.m, Address: uint64(int64(src.Address) + mi.offset), Line: make([]Line, int32(len(src.Line))), IsFolded: src.IsFolded}
	_ = l
	for __moxie_i, ln := range src.Line {
		_ = __moxie_i
		_ = ln
		var i int32 = int32(__moxie_i)
		_ = i
		l.Line[i] = pm.mapLine(ln)
	}

	k := l.key()
	_ = k
	if ll, ok := pm.locations.GetOK(k); ok {
		pm.locationsByID[src.ID] = ll
		return ll
	}
	pm.locationsByID[src.ID] = l
	pm.locations.Set(k, l)
	pm.p.Location = moxierun.Push(pm.p.Location, l)
	return l
}

func (l *Location) key() (out locationKey) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Location).key called on nil"))
	}
	key := locationKey{addr: l.Address, isFolded: l.IsFolded}
	_ = key
	if l.Mapping != nil {

		key.addr -= l.Mapping.Start
		key.mappingID = l.Mapping.ID
	}
	lines := make([][]byte, int32(len(l.Line))*2)
	_ = lines
	for __moxie_i, line := range l.Line {
		_ = __moxie_i
		_ = line
		var i int32 = int32(__moxie_i)
		_ = i
		if line.Function != nil {
			lines[i*2] = strconv.FormatUint(line.Function.ID, 16)
		}
		lines[i*2+1] = strconv.FormatInt(line.Line, 16)
	}
	key.lines = bytes.Join(lines, moxierun.Lit("|"))
	return key
}

type locationKey struct {
	addr      uint64
	mappingID uint64
	lines     []byte
	isFolded  bool
}

func (pm *profileMerger) mapMapping(src *Mapping) (out mapInfo) {
	if pm == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*profileMerger).mapMapping called on nil"))
	}
	if src == nil {
		return mapInfo{}
	}
	if cached, ok := pm.mappingsByID[src.ID]; ok {
		return cached
	}

	mk := src.key()
	_ = mk
	if known, ok := pm.mappings.GetOK(mk); ok {
		res := mapInfo{known, int64(known.Start) - int64(src.Start)}
		_ = res
		pm.mappingsByID[src.ID] = res
		return res
	}
	m := &Mapping{ID: uint64(int32(len(pm.p.Mapping)) + 1), Start: src.Start, Limit: src.Limit, Offset: src.Offset, File: src.File, BuildID: src.BuildID, HasFunctions: src.HasFunctions, HasFilenames: src.HasFilenames, HasLineNumbers: src.HasLineNumbers, HasInlineFrames: src.HasInlineFrames}
	_ = m
	pm.p.Mapping = moxierun.Push(pm.p.Mapping, m)

	pm.mappings.Set(mk, m)
	info := mapInfo{m, 0}
	_ = info
	pm.mappingsByID[src.ID] = info
	return info
}

func (m *Mapping) key() (out mappingKey) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Mapping).key called on nil"))
	}

	var mapsizeRounding uint64 = 0x1000
	_ = mapsizeRounding
	size := m.Limit - m.Start
	_ = size
	size = size + mapsizeRounding - 1
	size = size - (size % mapsizeRounding)
	key := mappingKey{size: size, offset: m.Offset}
	_ = key
	switch {
	case !moxierun.BytesEqual(m.BuildID, moxierun.Lit("")):
		key.buildIDOrFile = m.BuildID
	case !moxierun.BytesEqual(m.File, moxierun.Lit("")):
		key.buildIDOrFile = m.File
	default:
	}

	return key
}

type mappingKey struct {
	size          uint64
	offset        uint64
	buildIDOrFile []byte
}

func (pm *profileMerger) mapLine(src Line) (out Line) {
	if pm == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*profileMerger).mapLine called on nil"))
	}
	ln := Line{Function: pm.mapFunction(src.Function), Line: src.Line}
	_ = ln
	return ln
}

func (pm *profileMerger) mapFunction(src *Function) (out *Function) {
	if pm == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*profileMerger).mapFunction called on nil"))
	}
	if src == nil {
		return nil
	}
	if cached, ok := pm.functionsByID[src.ID]; ok {
		return cached
	}
	k := src.key()
	_ = k
	if known, ok := pm.functions.GetOK(k); ok {
		pm.functionsByID[src.ID] = known
		return known
	}
	f := &Function{ID: uint64(int32(len(pm.p.Function)) + 1), Name: src.Name, SystemName: src.SystemName, Filename: src.Filename, StartLine: src.StartLine}
	_ = f
	pm.functions.Set(k, f)
	pm.functionsByID[src.ID] = f
	pm.p.Function = moxierun.Push(pm.p.Function, f)
	return f
}

func (f *Function) key() (out functionKey) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Function).key called on nil"))
	}
	return functionKey{f.StartLine, f.Name, f.SystemName, f.Filename}
}

type functionKey struct {
	startLine  int64
	name       []byte
	systemName []byte
	fileName   []byte
}

func combineHeaders(srcs []*Profile) (out *Profile, rerr error) {
	for _, s := range moxierun.Reslice(srcs, int32(1), int32(len(srcs))) {
		_ = s
		if err := srcs[0].compatible(s); err != nil {
			return nil, err
		}
	}
	var timeNanos, durationNanos, period int64
	_ = timeNanos
	_ = durationNanos
	_ = period
	var comments [][]byte
	_ = comments
	seenComments := map[string]bool{}
	_ = seenComments
	var defaultSampleType []byte
	_ = defaultSampleType
	for _, s := range srcs {
		_ = s
		if timeNanos == 0 || s.TimeNanos < timeNanos {
			timeNanos = s.TimeNanos
		}
		durationNanos += s.DurationNanos
		if period == 0 || period < s.Period {
			period = s.Period
		}
		for _, c := range s.Comments {
			_ = c
			if seen := seenComments[string(c)]; !seen {
				comments = moxierun.Push(comments, c)
				seenComments[string(c)] = true
			}
		}
		if int32(len(defaultSampleType)) == 0 {
			defaultSampleType = s.DefaultSampleType
		}
	}
	p := &Profile{SampleType: make([]*ValueType, int32(len(srcs[0].SampleType))), DropFrames: srcs[0].DropFrames, KeepFrames: srcs[0].KeepFrames, TimeNanos: timeNanos, DurationNanos: durationNanos, PeriodType: srcs[0].PeriodType, Period: period, Comments: comments, DefaultSampleType: defaultSampleType}
	_ = p
	copy(p.SampleType, srcs[0].SampleType)
	return p, nil
}

func (p *Profile) compatible(pb *Profile) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).compatible called on nil"))
	}
	if !equalValueType(p.PeriodType, pb.PeriodType) {
		return fmt.Errorf(moxierun.Lit("incompatible period types %s and %s"), valueTypeText(p.PeriodType), valueTypeText(pb.PeriodType))
	}
	if int32(len(p.SampleType)) != int32(len(pb.SampleType)) {
		return fmt.Errorf(moxierun.Lit("incompatible sample types %s and %s"), valueTypesText(p.SampleType), valueTypesText(pb.SampleType))
	}
	for __moxie_i := range p.SampleType {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if !equalValueType(p.SampleType[i], pb.SampleType[i]) {
			return fmt.Errorf(moxierun.Lit("incompatible sample types %s and %s"), valueTypesText(p.SampleType), valueTypesText(pb.SampleType))
		}
	}
	return nil
}

func valueTypeText(t *ValueType) (s []byte) {
	if t == nil {
		return moxierun.Lit("<nil>")
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(t.Type), moxierun.Lit(":"), []byte(t.Unit)}))
}

func valueTypesText(ts []*ValueType) (s []byte) {
	s = moxierun.Lit("[")
	for __moxie_i, t := range ts {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(" "))
		}
		s = moxierun.Concat([]byte(s), []byte(valueTypeText(t)))
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("]")))
}

func equalValueType(st1 *ValueType, st2 *ValueType) (eq bool) {
	return moxierun.BytesEqual(st1.Type, st2.Type) && moxierun.BytesEqual(st1.Unit, st2.Unit)
}

func labelValuesText(vs [][]byte) (s []byte) {
	for _, v := range vs {
		_ = v
		s = moxierun.Concat([]byte(s), []byte(fmt.Sprintf(moxierun.Lit("%q"), v)))
	}
	return []byte(s)
}

func int64sHexText(vs []int64) (s []byte) {
	for __moxie_i, v := range vs {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(" "))
		}
		s = moxierun.Concat([]byte(s), []byte(hexUint64(uint64(v))))
	}
	return []byte(s)
}

func hexUint64(v uint64) (s []byte) {
	var digits = moxierun.Lit("0123456789abcdef")
	_ = digits
	s = moxierun.Lit("")
	for shift := int32(60); shift >= 0; shift -= 4 {
		d := (v >> uint32(shift)) & 0xf
		_ = d
		if d != 0 || int32(len(s)) > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Reslice(digits, int32(d), int32(d+1)))
		}
	}
	if int32(len(s)) == 0 {
		return moxierun.Lit("0")
	}
	return []byte(s)
}

//mxtogo:generated stringer
func (v profileMerger) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v mapInfo) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sampleKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v locationKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v mappingKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v functionKey) String() string {
	return string(moxierun.Render(v))
}
