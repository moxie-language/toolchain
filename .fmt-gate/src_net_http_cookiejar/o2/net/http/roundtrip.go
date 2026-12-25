package http

import "moxieout/moxierun"

func badRoundTrip(*Transport, *Request) (rresponse *Response, rerr error) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname badRoundTrip is not implemented"))
	panic("moxie: unreachable")
}

func (t *Transport) RoundTrip(req *Request) (rresponse *Response, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).RoundTrip called on nil"))
	}
	if t == nil {
		moxierun.Fatal(moxierun.Lit("transport is nil"))
	}
	return t.roundTrip(req)
}
