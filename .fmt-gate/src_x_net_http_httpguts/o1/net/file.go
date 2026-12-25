package net

import (
	"moxieout/moxierun"
	"moxieout/os"
)

type fileAddr struct {
	name []byte
}

func (f *fileAddr) Network() (rb []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*fileAddr).Network called on nil"))
	}
	return moxierun.Lit("file+net")
}

func (f fileAddr) String() (rs string) { return string(f.name) }

func FileConn(f *os.File) (c Conn, err error) {
	c, err = fileConn(f)
	if err != nil {
		err = &OpError{Op: moxierun.Lit("file"), Net: moxierun.Lit("file+net"), Source: nil, Addr: &fileAddr{name: []byte(f.Name())}, Err: err}
	}
	return c, err
}

func FileListener(f *os.File) (ln Listener, err error) {
	ln, err = fileListener(f)
	if err != nil {
		err = &OpError{Op: moxierun.Lit("file"), Net: moxierun.Lit("file+net"), Source: nil, Addr: &fileAddr{name: []byte(f.Name())}, Err: err}
	}
	return ln, err
}

func FilePacketConn(f *os.File) (c PacketConn, err error) {
	c, err = filePacketConn(f)
	if err != nil {
		err = &OpError{Op: moxierun.Lit("file"), Net: moxierun.Lit("file+net"), Source: nil, Addr: &fileAddr{name: []byte(f.Name())}, Err: err}
	}
	return c, err
}
