package profile

import (
	"moxieout/bytes"
	"moxieout/compress/gzip"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/time"
)

type Profile struct {
	SampleType         []*ValueType
	DefaultSampleType  []byte
	Sample             []*Sample
	Mapping            []*Mapping
	Location           []*Location
	Function           []*Function
	Comments           [][]byte
	DropFrames         []byte
	KeepFrames         []byte
	TimeNanos          int64
	DurationNanos      int64
	PeriodType         *ValueType
	Period             int64
	commentX           []int64
	dropFramesX        int64
	keepFramesX        int64
	stringTable        [][]byte
	defaultSampleTypeX int64
}

type ValueType struct {
	Type  []byte
	Unit  []byte
	typeX int64
	unitX int64
}

type Sample struct {
	Location    []*Location
	Value       []int64
	Label       map[string][][]byte
	NumLabel    map[string][]int64
	NumUnit     map[string][][]byte
	locationIDX []uint64
	labelX      []Label
}

type Label struct {
	keyX int64
	strX int64
	numX int64
}

type Mapping struct {
	ID              uint64
	Start           uint64
	Limit           uint64
	Offset          uint64
	File            []byte
	BuildID         []byte
	HasFunctions    bool
	HasFilenames    bool
	HasLineNumbers  bool
	HasInlineFrames bool
	fileX           int64
	buildIDX        int64
}

type Location struct {
	ID         uint64
	Mapping    *Mapping
	Address    uint64
	Line       []Line
	IsFolded   bool
	mappingIDX uint64
}

type Line struct {
	Function    *Function
	Line        int64
	functionIDX uint64
}

type Function struct {
	ID          uint64
	Name        []byte
	SystemName  []byte
	Filename    []byte
	StartLine   int64
	nameX       int64
	systemNameX int64
	filenameX   int64
}

func Parse(r io.Reader) (out *Profile, rerr error) {
	orig, oerr := io.ReadAll(r)
	_ = orig
	_ = oerr
	if oerr != nil {
		return nil, oerr
	}
	if int32(len(orig)) >= 2 && orig[0] == 0x1f && orig[1] == 0x8b {
		gz, gerr := gzip.NewReader(bytes.NewBuffer(orig))
		_ = gz
		_ = gerr
		if gerr != nil {
			return nil, fmt.Errorf(moxierun.Lit("decompressing profile: %v"), gerr)
		}
		data, derr := io.ReadAll(gz)
		_ = data
		_ = derr
		if derr != nil {
			return nil, fmt.Errorf(moxierun.Lit("decompressing profile: %v"), derr)
		}
		orig = data
	}
	p, perr := parseUncompressed(orig)
	_ = p
	_ = perr
	if perr != nil {
		return nil, fmt.Errorf(moxierun.Lit("parsing profile: %w"), perr)
	}
	if cerr := p.CheckValid(); cerr != nil {
		return nil, fmt.Errorf(moxierun.Lit("malformed profile: %v"), cerr)
	}
	return p, nil
}

var errMalformed error

var ErrNoData error

func init() {
	errMalformed = errors.New(moxierun.Lit("malformed profile format"))
	ErrNoData = errors.New(moxierun.Lit("empty input file"))
}

func parseUncompressed(data []byte) (out *Profile, rerr error) {
	if int32(len(data)) == 0 {
		return nil, ErrNoData
	}
	p := &Profile{}
	_ = p
	if err := unmarshal(data, p); err != nil {
		return nil, err
	}
	if err := p.postDecode(); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Profile) Write(w io.Writer) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).Write called on nil"))
	}
	p.preEncode()
	b := marshal(p)
	_ = b
	zw := gzip.NewWriter(w)
	_ = zw
	defer zw.Close()
	_, err := zw.Write(b)
	_ = err
	return err
}

func (p *Profile) CheckValid() (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).CheckValid called on nil"))
	}
	var sampleLen int32 = int32(len(p.SampleType))
	_ = sampleLen
	if sampleLen == 0 && int32(len(p.Sample)) != 0 {
		return fmt.Errorf(moxierun.Lit("missing sample type information"))
	}
	for _, s := range p.Sample {
		_ = s
		if int32(len(s.Value)) != sampleLen {
			return fmt.Errorf(moxierun.Lit("mismatch: sample has: %d values vs. %d types"), int32(len(s.Value)), int32(len(p.SampleType)))
		}
	}

	mappings := map[uint64]*Mapping{}
	_ = mappings
	for _, m := range p.Mapping {
		_ = m
		if m.ID == 0 {
			return fmt.Errorf(moxierun.Lit("found mapping with reserved ID=0"))
		}
		if mappings[m.ID] != nil {
			return fmt.Errorf(moxierun.Lit("multiple mappings with same id: %d"), m.ID)
		}
		mappings[m.ID] = m
	}
	functions := map[uint64]*Function{}
	_ = functions
	for _, f := range p.Function {
		_ = f
		if f.ID == 0 {
			return fmt.Errorf(moxierun.Lit("found function with reserved ID=0"))
		}
		if functions[f.ID] != nil {
			return fmt.Errorf(moxierun.Lit("multiple functions with same id: %d"), f.ID)
		}
		functions[f.ID] = f
	}
	locations := map[uint64]*Location{}
	_ = locations
	for _, l := range p.Location {
		_ = l
		if l.ID == 0 {
			return fmt.Errorf(moxierun.Lit("found location with reserved id=0"))
		}
		if locations[l.ID] != nil {
			return fmt.Errorf(moxierun.Lit("multiple locations with same id: %d"), l.ID)
		}
		locations[l.ID] = l
		if m := l.Mapping; m != nil {
			if m.ID == 0 || mappings[m.ID] != m {
				return fmt.Errorf(moxierun.Lit("inconsistent mapping: id=%d (location id=%d)"), m.ID, l.ID)
			}
		}
		for _, ln := range l.Line {
			_ = ln
			if f := ln.Function; f != nil {
				if f.ID == 0 || functions[f.ID] != f {
					return fmt.Errorf(moxierun.Lit("inconsistent function: id=%d (line function id=%d)"), f.ID, ln.Function.ID)
				}
			}
		}
	}
	return nil
}

func (p *Profile) Aggregate(inlineFrame bool, function bool, filename bool, linenumber bool, address bool) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).Aggregate called on nil"))
	}
	for _, m := range p.Mapping {
		_ = m
		m.HasInlineFrames = m.HasInlineFrames && inlineFrame
		m.HasFunctions = m.HasFunctions && function
		m.HasFilenames = m.HasFilenames && filename
		m.HasLineNumbers = m.HasLineNumbers && linenumber
	}

	if !function || !filename {
		for _, f := range p.Function {
			_ = f
			if !function {
				f.Name = moxierun.Lit("")
				f.SystemName = moxierun.Lit("")
			}
			if !filename {
				f.Filename = moxierun.Lit("")
			}
		}
	}

	if !inlineFrame || !address || !linenumber {
		for _, l := range p.Location {
			_ = l
			if !inlineFrame && int32(len(l.Line)) > 1 {
				l.Line = moxierun.Reslice(l.Line, int32(int32(len(l.Line))-1), int32(len(l.Line)))
			}
			if !linenumber {
				for __moxie_i := range l.Line {
					_ = __moxie_i
					var i int32 = int32(__moxie_i)
					_ = i
					l.Line[i].Line = 0
				}
			}
			if !address {
				l.Address = 0
			}
		}
	}
	return p.CheckValid()
}

func (p Profile) String() (out string) {
	ss := make([][]byte, 0, int32(len(p.Sample))+int32(len(p.Mapping))+int32(len(p.Location)))
	_ = ss
	if pt := p.PeriodType; pt != nil {
		ss = moxierun.Push(ss, fmt.Sprintf(moxierun.Lit("PeriodType: %s %s"), pt.Type, pt.Unit))
	}
	ss = moxierun.Push(ss, fmt.Sprintf(moxierun.Lit("Period: %d"), p.Period))
	if p.TimeNanos != 0 {
		ss = moxierun.Push(ss, fmt.Sprintf(moxierun.Lit("Time: %v"), time.Unix(0, p.TimeNanos)))
	}
	if p.DurationNanos != 0 {
		ss = moxierun.Push(ss, fmt.Sprintf(moxierun.Lit("Duration: %v"), time.Duration(p.DurationNanos)))
	}
	ss = moxierun.Push(ss, moxierun.Lit("Samples:"))
	var sh1 []byte
	_ = sh1
	for _, s := range p.SampleType {
		_ = s
		sh1 = moxierun.Concat([]byte(sh1), []byte(fmt.Sprintf(moxierun.Lit("%s/%s "), s.Type, s.Unit)))
	}
	ss = moxierun.Push(ss, bytes.TrimSpace([]byte(sh1)))
	for _, s := range p.Sample {
		_ = s
		var sv []byte
		_ = sv
		for _, v := range s.Value {
			_ = v
			sv = fmt.Sprintf(moxierun.Lit("%s %10d"), sv, v)
		}
		sv = moxierun.Concat([]byte(sv), moxierun.Lit(": "))
		for _, l := range s.Location {
			_ = l
			sv = moxierun.Concat([]byte(sv), []byte(fmt.Sprintf(moxierun.Lit("%d "), l.ID)))
		}
		ss = moxierun.Push(ss, []byte(sv))
		var labelHeader = moxierun.Lit("                ")
		_ = labelHeader
		if int32(len(s.Label)) > 0 {
			ls := labelHeader
			_ = ls
			for _, k := range moxierun.SortedKeys(s.Label) {
				_ = k
				v := s.Label[k]
				_ = v
				ls = moxierun.Concat([]byte(ls), []byte(fmt.Sprintf(moxierun.Lit("%s:%s "), k, byteSlicesText(v))))
			}

			ss = moxierun.Push(ss, ls)
		}
		if int32(len(s.NumLabel)) > 0 {
			ls := labelHeader
			_ = ls
			for _, k := range moxierun.SortedKeys(s.NumLabel) {
				_ = k
				v := s.NumLabel[k]
				_ = v
				ls = moxierun.Concat([]byte(ls), []byte(fmt.Sprintf(moxierun.Lit("%s:%s "), k, int64sText(v))))
			}

			ss = moxierun.Push(ss, ls)
		}
	}
	ss = moxierun.Push(ss, moxierun.Lit("Locations"))
	for _, l := range p.Location {
		_ = l
		locStr := fmt.Sprintf(moxierun.Lit("%6d: %#x "), l.ID, l.Address)
		_ = locStr
		if m := l.Mapping; m != nil {
			locStr = moxierun.Concat([]byte(locStr), []byte(fmt.Sprintf(moxierun.Lit("M=%d "), m.ID)))
		}
		if int32(len(l.Line)) == 0 {
			ss = moxierun.Push(ss, locStr)
		}
		for __moxie_i := range l.Line {
			_ = __moxie_i
			var li int32 = int32(__moxie_i)
			_ = li
			lnStr := moxierun.Lit("??")
			_ = lnStr
			if fn := l.Line[li].Function; fn != nil {
				lnStr = fmt.Sprintf(moxierun.Lit("%s %s:%d s=%d"), fn.Name, fn.Filename, l.Line[li].Line, fn.StartLine)
				if !moxierun.BytesEqual(fn.Name, fn.SystemName) {
					lnStr = moxierun.ConcatN([][]byte{[]byte(lnStr), moxierun.Lit("("), []byte(fn.SystemName), moxierun.Lit(")")})
				}
			}
			ss = moxierun.Push(ss, moxierun.Concat([]byte(locStr), []byte(lnStr)))

			locStr = moxierun.Lit("             ")
		}
	}
	ss = moxierun.Push(ss, moxierun.Lit("Mappings"))
	for _, m := range p.Mapping {
		_ = m
		bits := moxierun.Lit("")
		_ = bits
		if m.HasFunctions {
			bits = moxierun.Concat([]byte(bits), moxierun.Lit("[FN]"))
		}
		if m.HasFilenames {
			bits = moxierun.Concat([]byte(bits), moxierun.Lit("[FL]"))
		}
		if m.HasLineNumbers {
			bits = moxierun.Concat([]byte(bits), moxierun.Lit("[LN]"))
		}
		if m.HasInlineFrames {
			bits = moxierun.Concat([]byte(bits), moxierun.Lit("[IN]"))
		}
		ss = moxierun.Push(ss, fmt.Sprintf(moxierun.Lit("%d: %#x/%#x/%#x %s %s %s"), m.ID, m.Start, m.Limit, m.Offset, m.File, m.BuildID, bits))
	}
	return string(moxierun.Concat([]byte(bytes.Join(ss, moxierun.Lit("\n"))), moxierun.Lit("\n")))
}

func (p *Profile) Merge(pb *Profile, r float64) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).Merge called on nil"))
	}
	if err := p.Compatible(pb); err != nil {
		return err
	}
	pb = pb.Copy()

	if pb.Period > p.Period {
		p.Period = pb.Period
	}
	p.DurationNanos += pb.DurationNanos
	p.Mapping = moxierun.Push(p.Mapping, pb.Mapping...)
	for __moxie_i, m := range p.Mapping {
		_ = __moxie_i
		_ = m
		var i int32 = int32(__moxie_i)
		_ = i
		m.ID = uint64(i + 1)
	}
	p.Location = moxierun.Push(p.Location, pb.Location...)
	for __moxie_i, l := range p.Location {
		_ = __moxie_i
		_ = l
		var i int32 = int32(__moxie_i)
		_ = i
		l.ID = uint64(i + 1)
	}
	p.Function = moxierun.Push(p.Function, pb.Function...)
	for __moxie_i, f := range p.Function {
		_ = __moxie_i
		_ = f
		var i int32 = int32(__moxie_i)
		_ = i
		f.ID = uint64(i + 1)
	}
	if r != 1.0 {
		for _, s := range pb.Sample {
			_ = s
			for __moxie_i, v := range s.Value {
				_ = __moxie_i
				_ = v
				var i int32 = int32(__moxie_i)
				_ = i
				s.Value[i] = int64((float64(v) * r))
			}
		}
	}
	p.Sample = moxierun.Push(p.Sample, pb.Sample...)
	return p.CheckValid()
}

func int64sText(xs []int64) (s []byte) {
	s = moxierun.Lit("[")
	for __moxie_i, x := range xs {
		_ = __moxie_i
		_ = x
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(" "))
		}
		s = moxierun.Concat([]byte(s), []byte(moxierun.Text(x)))
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("]")))
}

func byteSlicesText(xs [][]byte) (s []byte) {
	for __moxie_i, x := range xs {
		_ = __moxie_i
		_ = x
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(" "))
		}
		s = moxierun.Concat([]byte(s), []byte(x))
	}
	return []byte(s)
}

func (p *Profile) Compatible(pb *Profile) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).Compatible called on nil"))
	}
	if !compatibleValueTypes(p.PeriodType, pb.PeriodType) {
		return fmt.Errorf(moxierun.Lit("incompatible period types %s and %s"), valueTypeText(p.PeriodType), valueTypeText(pb.PeriodType))
	}
	if int32(len(p.SampleType)) != int32(len(pb.SampleType)) {
		return fmt.Errorf(moxierun.Lit("incompatible sample types %s and %s"), valueTypesText(p.SampleType), valueTypesText(pb.SampleType))
	}
	for __moxie_i := range p.SampleType {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if !compatibleValueTypes(p.SampleType[i], pb.SampleType[i]) {
			return fmt.Errorf(moxierun.Lit("incompatible sample types %s and %s"), valueTypesText(p.SampleType), valueTypesText(pb.SampleType))
		}
	}
	return nil
}

func (p *Profile) HasFunctions() (has bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).HasFunctions called on nil"))
	}
	for _, l := range p.Location {
		_ = l
		if l.Mapping == nil || !l.Mapping.HasFunctions {
			return false
		}
	}
	return true
}

func (p *Profile) HasFileLines() (has bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).HasFileLines called on nil"))
	}
	for _, l := range p.Location {
		_ = l
		if l.Mapping == nil || (!l.Mapping.HasFilenames || !l.Mapping.HasLineNumbers) {
			return false
		}
	}
	return true
}

func compatibleValueTypes(v1 *ValueType, v2 *ValueType) (eq bool) {
	if v1 == nil || v2 == nil {
		return true
	}
	return moxierun.BytesEqual(v1.Type, v2.Type) && moxierun.BytesEqual(v1.Unit, v2.Unit)
}

func (p *Profile) Copy() (out *Profile) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).Copy called on nil"))
	}
	p.preEncode()
	b := marshal(p)
	_ = b
	pp := &Profile{}
	_ = pp
	if err := unmarshal(b, pp); err != nil {
		moxierun.Fatal(err.Error())
	}
	if err := pp.postDecode(); err != nil {
		moxierun.Fatal(err.Error())
	}
	return pp
}

type Demangler func(name [][]byte) (map[string][]byte, error)

func (p *Profile) Demangle(d Demangler) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).Demangle called on nil"))
	}

	var names [][]byte
	_ = names
	for _, fn := range p.Function {
		_ = fn
		names = moxierun.Push(names, fn.SystemName)
	}

	demangled, err := d(names)
	_ = demangled
	_ = err
	if err != nil {
		return err
	}
	for _, fn := range p.Function {
		_ = fn
		if dd, ok := demangled[string(fn.SystemName)]; ok {
			fn.Name = dd
		}
	}
	return nil
}

func (p *Profile) Empty() (empty bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).Empty called on nil"))
	}
	return int32(len(p.Sample)) == 0
}

func (p *Profile) Scale(ratio float64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).Scale called on nil"))
	}
	if ratio == 1 {
		return
	}
	ratios := make([]float64, int32(len(p.SampleType)))
	_ = ratios
	for __moxie_i := range p.SampleType {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		ratios[i] = ratio
	}
	p.ScaleN(ratios)
}

func (p *Profile) ScaleN(ratios []float64) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).ScaleN called on nil"))
	}
	if int32(len(p.SampleType)) != int32(len(ratios)) {
		return fmt.Errorf(moxierun.Lit("mismatched scale ratios, got %d, want %d"), int32(len(ratios)), int32(len(p.SampleType)))
	}
	allOnes := true
	_ = allOnes
	for _, r := range ratios {
		_ = r
		if r != 1 {
			allOnes = false
			break
		}
	}
	if allOnes {
		return nil
	}
	for _, s := range p.Sample {
		_ = s
		for __moxie_i, v := range s.Value {
			_ = __moxie_i
			_ = v
			var i int32 = int32(__moxie_i)
			_ = i
			if ratios[i] != 1 {
				s.Value[i] = int64(float64(v) * ratios[i])
			}
		}
	}
	return nil
}

//mxtogo:generated stringer
func (v ValueType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Sample) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Label) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Mapping) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Location) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Line) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Function) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Demangler) String() string {
	return string("func(name []string) (map[string]string, error)")
}
