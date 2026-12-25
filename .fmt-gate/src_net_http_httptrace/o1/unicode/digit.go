package unicode

import "moxieout/moxierun"

func (t *Tables) IsDigit(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsDigit called on nil"))
	}
	if r <= MaxLatin1 {
		return '0' <= r && r <= '9'
	}
	return isExcludingLatin(t.digit, r)
}
