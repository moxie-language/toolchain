package net

import (
	"moxieout/context"
	"moxieout/moxierun"
)

var cgoAvailable = false

func cgoLookupHost(_ context.Context, name []byte) (rbyte [][]byte, rerr error) {
	return nil, &DNSError{Err: moxierun.Lit("cgo resolver not available"), Name: name}
}

func cgoLookupPort(_ context.Context, network []byte, service []byte) (rn int32, rerr error) {
	return 0, &DNSError{Err: moxierun.Lit("cgo resolver not available"), Name: moxierun.ConcatN([][]byte{[]byte(network), moxierun.Lit("/"), []byte(service)})}
}

func cgoLookupIP(_ context.Context, network []byte, name []byte) (riPAddr []IPAddr, rerr error) {
	return nil, &DNSError{Err: moxierun.Lit("cgo resolver not available"), Name: name}
}

func cgoLookupCNAME(_ context.Context, name []byte) (rb []byte, rerr error, rok bool) {
	return moxierun.Lit(""), nil, false
}

func cgoLookupPTR(_ context.Context, addr []byte) (rbyte [][]byte, rerr error) {
	return nil, &DNSError{Err: moxierun.Lit("cgo resolver not available"), Name: addr}
}
