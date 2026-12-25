package sha3

import "moxieout/moxierun"

func keccakF1600(a []byte) { keccakF1600Generic(a) }

func (d *Digest) write(p []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).write called on nil"))
	}
	return d.writeGeneric(p)
}

func (d *Digest) read(out []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).read called on nil"))
	}
	return d.readGeneric(out)
}

func (d *Digest) sum(b []byte) (ret0 []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).sum called on nil"))
	}
	return []byte(d.sumGeneric(b))
}
