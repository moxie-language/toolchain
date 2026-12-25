package node

import "moxieout/moxierun"

func OnLine(fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func OnClose(fn func()) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func WriteLine(s []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func WriteErr(s []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func Exit(code int32) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func NowSeconds() (n int64) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }
