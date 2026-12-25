package profile

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/sort"
)

func (p *Profile) decoder() (ds []decoder) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).decoder called on nil"))
	}
	return []decoder{nil, func(b *buffer, m message) error {

		x := &ValueType{}
		_ = x
		pp := m.(*Profile)
		_ = pp
		pp.SampleType = moxierun.Push(pp.SampleType, x)
		return decodeMessage(b, x)
	}, func(b *buffer, m message) error {

		x := &Sample{}
		_ = x
		pp := m.(*Profile)
		_ = pp
		pp.Sample = moxierun.Push(pp.Sample, x)
		return decodeMessage(b, x)
	}, func(b *buffer, m message) error {

		x := &Mapping{}
		_ = x
		pp := m.(*Profile)
		_ = pp
		pp.Mapping = moxierun.Push(pp.Mapping, x)
		return decodeMessage(b, x)
	}, func(b *buffer, m message) error {

		x := &Location{}
		_ = x
		pp := m.(*Profile)
		_ = pp
		pp.Location = moxierun.Push(pp.Location, x)
		return decodeMessage(b, x)
	}, func(b *buffer, m message) error {

		x := &Function{}
		_ = x
		pp := m.(*Profile)
		_ = pp
		pp.Function = moxierun.Push(pp.Function, x)
		return decodeMessage(b, x)
	}, func(b *buffer, m message) error {

		err := decodeStrings(b, &m.(*Profile).stringTable)
		_ = err
		if err != nil {
			return err
		}
		if int32(len(m.(*Profile).stringTable[0])) != 0 {
			return errors.New(moxierun.Lit("string_table[0] must be ''"))
		}
		return nil
	}, func(b *buffer, m message) error {

		return decodeInt64(b, &m.(*Profile).dropFramesX)
	}, func(b *buffer, m message) error {

		return decodeInt64(b, &m.(*Profile).keepFramesX)
	}, func(b *buffer, m message) error {

		return decodeInt64(b, &m.(*Profile).TimeNanos)
	}, func(b *buffer, m message) error {

		return decodeInt64(b, &m.(*Profile).DurationNanos)
	}, func(b *buffer, m message) error {

		x := &ValueType{}
		_ = x
		pp := m.(*Profile)
		_ = pp
		pp.PeriodType = x
		return decodeMessage(b, x)
	}, func(b *buffer, m message) error {

		return decodeInt64(b, &m.(*Profile).Period)
	}, func(b *buffer, m message) error {

		return decodeInt64s(b, &m.(*Profile).commentX)
	}, func(b *buffer, m message) error {

		return decodeInt64(b, &m.(*Profile).defaultSampleTypeX)
	}}
}

func (p *Profile) preEncode() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).preEncode called on nil"))
	}
	strings := map[string]int32{}
	_ = strings
	addString(strings, moxierun.Lit(""))
	var keys [][]byte
	_ = keys
	var vs [][]byte
	_ = vs
	var numKeys [][]byte
	_ = numKeys
	var nvs []int64
	_ = nvs
	for _, st := range p.SampleType {
		_ = st
		st.typeX = addString(strings, st.Type)
		st.unitX = addString(strings, st.Unit)
	}
	for _, s := range p.Sample {
		_ = s
		s.labelX = nil
		keys = nil
		for _, k := range moxierun.SortedKeys(s.Label) {
			_ = k
			keys = moxierun.Push(keys, []byte(k))
		}
		sort.Strings(keys)
		for _, k := range keys {
			_ = k
			vs = s.Label[string(k)]
			for _, v := range vs {
				_ = v
				s.labelX = moxierun.Push(s.labelX, Label{keyX: addString(strings, k), strX: addString(strings, v)})
			}
		}
		numKeys = nil
		for _, k := range moxierun.SortedKeys(s.NumLabel) {
			_ = k
			numKeys = moxierun.Push(numKeys, []byte(k))
		}
		sort.Strings(numKeys)
		for _, k := range numKeys {
			_ = k
			nvs = s.NumLabel[string(k)]
			for _, v := range nvs {
				_ = v
				s.labelX = moxierun.Push(s.labelX, Label{keyX: addString(strings, k), numX: v})
			}
		}
		s.locationIDX = nil
		for _, l := range s.Location {
			_ = l
			s.locationIDX = moxierun.Push(s.locationIDX, l.ID)
		}
	}
	for _, m := range p.Mapping {
		_ = m
		m.fileX = addString(strings, m.File)
		m.buildIDX = addString(strings, m.BuildID)
	}
	for _, l := range p.Location {
		_ = l
		for __moxie_i, ln := range l.Line {
			_ = __moxie_i
			_ = ln
			var i int32 = int32(__moxie_i)
			_ = i
			if ln.Function != nil {
				l.Line[i].functionIDX = ln.Function.ID
			} else {
				l.Line[i].functionIDX = 0
			}
		}
		if l.Mapping != nil {
			l.mappingIDX = l.Mapping.ID
		} else {
			l.mappingIDX = 0
		}
	}
	for _, f := range p.Function {
		_ = f
		f.nameX = addString(strings, f.Name)
		f.systemNameX = addString(strings, f.SystemName)
		f.filenameX = addString(strings, f.Filename)
	}
	p.dropFramesX = addString(strings, p.DropFrames)
	p.keepFramesX = addString(strings, p.KeepFrames)
	if pt := p.PeriodType; pt != nil {
		pt.typeX = addString(strings, pt.Type)
		pt.unitX = addString(strings, pt.Unit)
	}
	p.stringTable = make([][]byte, int32(len(strings)))
	for _, s := range moxierun.SortedKeys(strings) {
		_ = s
		i := strings[s]
		_ = i
		p.stringTable[i] = []byte(s)
	}
}

func (p *Profile) encode(b *buffer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).encode called on nil"))
	}
	for _, x := range p.SampleType {
		_ = x
		encodeMessage(b, 1, x)
	}
	for _, x := range p.Sample {
		_ = x
		encodeMessage(b, 2, x)
	}
	for _, x := range p.Mapping {
		_ = x
		encodeMessage(b, 3, x)
	}
	for _, x := range p.Location {
		_ = x
		encodeMessage(b, 4, x)
	}
	for _, x := range p.Function {
		_ = x
		encodeMessage(b, 5, x)
	}
	encodeStrings(b, 6, p.stringTable)
	encodeInt64Opt(b, 7, p.dropFramesX)
	encodeInt64Opt(b, 8, p.keepFramesX)
	encodeInt64Opt(b, 9, p.TimeNanos)
	encodeInt64Opt(b, 10, p.DurationNanos)
	if pt := p.PeriodType; pt != nil && (pt.typeX != 0 || pt.unitX != 0) {
		encodeMessage(b, 11, p.PeriodType)
	}
	encodeInt64Opt(b, 12, p.Period)
}

func (p *Profile) postDecode() (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).postDecode called on nil"))
	}
	var err error
	_ = err
	var key, value []byte
	_ = key
	_ = value
	var labels map[string][][]byte
	_ = labels
	var numLabels map[string][]int64
	_ = numLabels
	var c []byte
	_ = c
	mappings := map[uint64]*Mapping{}
	_ = mappings
	for _, m := range p.Mapping {
		_ = m
		m.File, err = getString(p.stringTable, &m.fileX, err)
		m.BuildID, err = getString(p.stringTable, &m.buildIDX, err)
		mappings[m.ID] = m
	}
	functions := map[uint64]*Function{}
	_ = functions
	for _, f := range p.Function {
		_ = f
		f.Name, err = getString(p.stringTable, &f.nameX, err)
		f.SystemName, err = getString(p.stringTable, &f.systemNameX, err)
		f.Filename, err = getString(p.stringTable, &f.filenameX, err)
		functions[f.ID] = f
	}
	locations := map[uint64]*Location{}
	_ = locations
	for _, l := range p.Location {
		_ = l
		l.Mapping = mappings[l.mappingIDX]
		l.mappingIDX = 0
		for __moxie_i, ln := range l.Line {
			_ = __moxie_i
			_ = ln
			var i int32 = int32(__moxie_i)
			_ = i
			if id := ln.functionIDX; id != 0 {
				l.Line[i].Function = functions[id]
				if l.Line[i].Function == nil {
					return fmt.Errorf(moxierun.Lit("Function ID %d not found"), id)
				}
				l.Line[i].functionIDX = 0
			}
		}
		locations[l.ID] = l
	}
	for _, st := range p.SampleType {
		_ = st
		st.Type, err = getString(p.stringTable, &st.typeX, err)
		st.Unit, err = getString(p.stringTable, &st.unitX, err)
	}
	for _, s := range p.Sample {
		_ = s
		labels = map[string][][]byte{}
		numLabels = map[string][]int64{}
		for _, l := range s.labelX {
			_ = l
			key, err = getString(p.stringTable, &l.keyX, err)
			if l.strX != 0 {
				value, err = getString(p.stringTable, &l.strX, err)
				labels[string(key)] = moxierun.Push(labels[string(key)], value)
			} else {
				numLabels[string(key)] = moxierun.Push(numLabels[string(key)], l.numX)
			}
		}
		if int32(len(labels)) > 0 {
			s.Label = labels
		}
		if int32(len(numLabels)) > 0 {
			s.NumLabel = numLabels
		}
		s.Location = nil
		for _, lid := range s.locationIDX {
			_ = lid
			s.Location = moxierun.Push(s.Location, locations[lid])
		}
		s.locationIDX = nil
	}
	p.DropFrames, err = getString(p.stringTable, &p.dropFramesX, err)
	p.KeepFrames, err = getString(p.stringTable, &p.keepFramesX, err)
	if pt := p.PeriodType; pt == nil {
		p.PeriodType = &ValueType{}
	}
	if pt := p.PeriodType; pt != nil {
		pt.Type, err = getString(p.stringTable, &pt.typeX, err)
		pt.Unit, err = getString(p.stringTable, &pt.unitX, err)
	}
	for _, i := range p.commentX {
		_ = i
		c, err = getString(p.stringTable, &i, err)
		p.Comments = moxierun.Push(p.Comments, c)
	}
	p.commentX = nil
	p.DefaultSampleType, err = getString(p.stringTable, &p.defaultSampleTypeX, err)
	p.stringTable = nil
	return err
}

func (p *ValueType) decoder() (ds []decoder) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*ValueType).decoder called on nil"))
	}
	return []decoder{nil, func(b *buffer, m message) error {

		return decodeInt64(b, &m.(*ValueType).typeX)
	}, func(b *buffer, m message) error {
		return decodeInt64(b, &m.(*ValueType).unitX)
	}}
}

func (p *ValueType) encode(b *buffer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*ValueType).encode called on nil"))
	}
	encodeInt64Opt(b, 1, p.typeX)
	encodeInt64Opt(b, 2, p.unitX)
}

func (p *Sample) decoder() (ds []decoder) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Sample).decoder called on nil"))
	}
	return []decoder{nil, func(b *buffer, m message) error {

		return decodeUint64s(b, &m.(*Sample).locationIDX)
	}, func(b *buffer, m message) error {
		return decodeInt64s(b, &m.(*Sample).Value)
	}, func(b *buffer, m message) error {
		s := m.(*Sample)
		_ = s
		var n int32 = int32(len(s.labelX))
		_ = n
		s.labelX = moxierun.Push(s.labelX, Label{})
		return decodeMessage(b, &s.labelX[n])
	}}
}

func (p *Sample) encode(b *buffer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Sample).encode called on nil"))
	}
	encodeUint64s(b, 1, p.locationIDX)
	for _, x := range p.Value {
		_ = x
		encodeInt64(b, 2, x)
	}
	for _, x := range p.labelX {
		_ = x
		encodeMessage(b, 3, &x)
	}
}

func (p *Label) decoder() (ds []decoder) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Label).decoder called on nil"))
	}
	return []decoder{nil, func(b *buffer, m message) error {

		return decodeInt64(b, &m.(*Label).keyX)
	}, func(b *buffer, m message) error {
		return decodeInt64(b, &m.(*Label).strX)
	}, func(b *buffer, m message) error {
		return decodeInt64(b, &m.(*Label).numX)
	}}
}

func (p *Label) encode(b *buffer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Label).encode called on nil"))
	}
	encodeInt64Opt(b, 1, p.keyX)
	encodeInt64Opt(b, 2, p.strX)
	encodeInt64Opt(b, 3, p.numX)
}

func (p *Mapping) decoder() (ds []decoder) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Mapping).decoder called on nil"))
	}
	return []decoder{nil, func(b *buffer, m message) error {

		return decodeUint64(b, &m.(*Mapping).ID)
	}, func(b *buffer, m message) error {
		return decodeUint64(b, &m.(*Mapping).Start)
	}, func(b *buffer, m message) error {
		return decodeUint64(b, &m.(*Mapping).Limit)
	}, func(b *buffer, m message) error {
		return decodeUint64(b, &m.(*Mapping).Offset)
	}, func(b *buffer, m message) error {
		return decodeInt64(b, &m.(*Mapping).fileX)
	}, func(b *buffer, m message) error {
		return decodeInt64(b, &m.(*Mapping).buildIDX)
	}, func(b *buffer, m message) error {
		return decodeBool(b, &m.(*Mapping).HasFunctions)
	}, func(b *buffer, m message) error {
		return decodeBool(b, &m.(*Mapping).HasFilenames)
	}, func(b *buffer, m message) error {
		return decodeBool(b, &m.(*Mapping).HasLineNumbers)
	}, func(b *buffer, m message) error {
		return decodeBool(b, &m.(*Mapping).HasInlineFrames)
	}}
}

func (p *Mapping) encode(b *buffer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Mapping).encode called on nil"))
	}
	encodeUint64Opt(b, 1, p.ID)
	encodeUint64Opt(b, 2, p.Start)
	encodeUint64Opt(b, 3, p.Limit)
	encodeUint64Opt(b, 4, p.Offset)
	encodeInt64Opt(b, 5, p.fileX)
	encodeInt64Opt(b, 6, p.buildIDX)
	encodeBoolOpt(b, 7, p.HasFunctions)
	encodeBoolOpt(b, 8, p.HasFilenames)
	encodeBoolOpt(b, 9, p.HasLineNumbers)
	encodeBoolOpt(b, 10, p.HasInlineFrames)
}

func (p *Location) decoder() (ds []decoder) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Location).decoder called on nil"))
	}
	return []decoder{nil, func(b *buffer, m message) error {

		return decodeUint64(b, &m.(*Location).ID)
	}, func(b *buffer, m message) error {
		return decodeUint64(b, &m.(*Location).mappingIDX)
	}, func(b *buffer, m message) error {
		return decodeUint64(b, &m.(*Location).Address)
	}, func(b *buffer, m message) error {
		pp := m.(*Location)
		_ = pp
		var n int32 = int32(len(pp.Line))
		_ = n
		pp.Line = moxierun.Push(pp.Line, Line{})
		return decodeMessage(b, &pp.Line[n])
	}}
}

func (p *Location) encode(b *buffer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Location).encode called on nil"))
	}
	encodeUint64Opt(b, 1, p.ID)
	encodeUint64Opt(b, 2, p.mappingIDX)
	encodeUint64Opt(b, 3, p.Address)
	for __moxie_i := range p.Line {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		encodeMessage(b, 4, &p.Line[i])
	}
}

func (p *Line) decoder() (ds []decoder) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Line).decoder called on nil"))
	}
	return []decoder{nil, func(b *buffer, m message) error {

		return decodeUint64(b, &m.(*Line).functionIDX)
	}, func(b *buffer, m message) error {
		return decodeInt64(b, &m.(*Line).Line)
	}}
}

func (p *Line) encode(b *buffer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Line).encode called on nil"))
	}
	encodeUint64Opt(b, 1, p.functionIDX)
	encodeInt64Opt(b, 2, p.Line)
}

func (p *Function) decoder() (ds []decoder) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Function).decoder called on nil"))
	}
	return []decoder{nil, func(b *buffer, m message) error {

		return decodeUint64(b, &m.(*Function).ID)
	}, func(b *buffer, m message) error {
		return decodeInt64(b, &m.(*Function).nameX)
	}, func(b *buffer, m message) error {
		return decodeInt64(b, &m.(*Function).systemNameX)
	}, func(b *buffer, m message) error {
		return decodeInt64(b, &m.(*Function).filenameX)
	}, func(b *buffer, m message) error {
		return decodeInt64(b, &m.(*Function).StartLine)
	}}
}

func (p *Function) encode(b *buffer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Function).encode called on nil"))
	}
	encodeUint64Opt(b, 1, p.ID)
	encodeInt64Opt(b, 2, p.nameX)
	encodeInt64Opt(b, 3, p.systemNameX)
	encodeInt64Opt(b, 4, p.filenameX)
	encodeInt64Opt(b, 5, p.StartLine)
}

func addString(strings map[string]int32, s []byte) (idx int64) {
	i, ok := strings[string(s)]
	_ = i
	_ = ok
	if !ok {
		i = int32(len(strings))
		strings[string(s)] = i
	}
	return int64(i)
}

func getString(strings [][]byte, strng *int64, err error) (out []byte, rerr error) {
	if err != nil {
		return moxierun.Lit(""), err
	}
	s := int32(*strng)
	_ = s
	if s < 0 || s >= int32(len(strings)) {
		return moxierun.Lit(""), errMalformed
	}
	*strng = 0
	return []byte(strings[s]), nil
}
