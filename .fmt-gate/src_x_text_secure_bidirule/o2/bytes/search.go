package bytes

import "moxieout/moxierun"

type stringFinder struct {
	pattern        []byte
	badCharSkip    []int32
	goodSuffixSkip []int32
}

func makeStringFinder(pattern []byte) (ret *stringFinder) {
	f := &stringFinder{pattern: pattern, badCharSkip: make([]int32, 256), goodSuffixSkip: make([]int32, int32(len(pattern)))}
	_ = f
	var last int32 = int32(len(pattern)) - 1
	_ = last

	for __moxie_i := range f.badCharSkip {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		f.badCharSkip[i] = int32(len(pattern))
	}

	for i := int32(0); i < last; i++ {
		f.badCharSkip[pattern[i]] = last - i
	}
	var lastPrefix int32 = last
	_ = lastPrefix
	for i := int32(last); i >= 0; i-- {
		if HasPrefix(pattern, moxierun.Reslice(pattern, int32(i+1), int32(len(pattern)))) {
			lastPrefix = i + 1
		}

		f.goodSuffixSkip[i] = lastPrefix + last - i
	}

	for i := int32(0); i < last; i++ {
		lenSuffix := longestCommonSuffix(pattern, moxierun.Reslice(pattern, int32(1), int32(i+1)))
		_ = lenSuffix
		if pattern[i-lenSuffix] != pattern[last-lenSuffix] {

			f.goodSuffixSkip[last-lenSuffix] = lenSuffix + last - i
		}
	}
	return f
}

func longestCommonSuffix(a []byte, b []byte) (i int32) {
	for ; i < int32(len(a)) && i < int32(len(b)); i++ {
		if a[int32(len(a))-1-i] != b[int32(len(b))-1-i] {
			break
		}
	}
	return
}

func (f *stringFinder) next(text []byte) (ret int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*stringFinder).next called on nil"))
	}
	var i int32 = int32(len(f.pattern)) - 1
	_ = i
	for i < int32(len(text)) {
		var j int32 = int32(len(f.pattern)) - 1
		_ = j
		for j >= 0 && text[i] == f.pattern[j] {
			i--
			j--
		}
		if j < 0 {
			return i + 1
		}
		i += max(f.badCharSkip[text[i]], f.goodSuffixSkip[j])
	}
	return -1
}
//mxtogo:generated stringer
func (v stringFinder) String() string {
	return string(moxierun.Render(v))
}
