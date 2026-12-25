package rand

import "moxieout/io"

func Reader() (r io.Reader) { return _reader() }

func Read(b []byte) (n int32, err error) { return io.ReadFull(_reader(), b) }
