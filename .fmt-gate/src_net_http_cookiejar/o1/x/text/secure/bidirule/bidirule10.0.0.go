package bidirule

import "moxieout/moxierun"

func (t *Transformer) isFinal() (out bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidirule.(*Transformer).isFinal called on nil"))
	}
	return t.state == ruleLTRFinal || t.state == ruleRTLFinal || t.state == ruleInitial
}
