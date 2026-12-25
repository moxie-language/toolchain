package profile

import "moxieout/moxierun"

type TagMatch func(key []byte, val []byte, nval int64) bool

func (p *Profile) FilterSamplesByTag(focus TagMatch, ignore TagMatch) (fm bool, im bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profile.(*Profile).FilterSamplesByTag called on nil"))
	}
	samples := make([]*Sample, 0, int32(len(p.Sample)))
	_ = samples
	var focused, ignored bool
	_ = focused
	_ = ignored
	for _, s := range p.Sample {
		_ = s
		focused, ignored = focusedSample(s, focus, ignore)
		fm = fm || focused
		im = im || ignored
		if focused && !ignored {
			samples = moxierun.Push(samples, s)
		}
	}
	p.Sample = samples
	return fm, im
}

func focusedSample(s *Sample, focus TagMatch, ignore TagMatch) (fm bool, im bool) {
	fm = focus == nil
	for _, key := range moxierun.SortedKeys(s.Label) {
		_ = key
		vals := s.Label[key]
		_ = vals
		for _, val := range vals {
			_ = val
			if ignore != nil && ignore(key, val, 0) {
				im = true
			}
			if !fm && focus(key, val, 0) {
				fm = true
			}
		}
	}
	for _, key := range moxierun.SortedKeys(s.NumLabel) {
		_ = key
		vals := s.NumLabel[key]
		_ = vals
		for _, val := range vals {
			_ = val
			if ignore != nil && ignore(key, moxierun.Lit(""), val) {
				im = true
			}
			if !fm && focus(key, moxierun.Lit(""), val) {
				fm = true
			}
		}
	}

	return fm, im
}
//mxtogo:generated stringer
func (v TagMatch) String() string {
	return string("func(key string, val string, nval int64) bool")
}
