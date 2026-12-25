package ws

import "moxieout/moxierun"

func Dial(url []byte, onMessage func(int32, []byte), onOpen func(int32), onClose func(int32, int32, []byte), onError func(int32)) (c Conn) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func Send(conn Conn, msg []byte) (ok bool) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func Close(conn Conn) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func ReadyState(conn Conn) (n int32) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}
