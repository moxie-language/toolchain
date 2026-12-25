package goarch

import "moxieout/moxierun"

var GOARCH = moxierun.Lit(`amd64`)

var IsAmd64 int32 = 1

var IsArm64 int32 = 0

var IsWasm int32 = 0
