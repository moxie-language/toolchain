package asan

import (
	"unsafe"
)

var Enabled = false

func Read(addr unsafe.Pointer, n uintptr) {
}

func Write(addr unsafe.Pointer, n uintptr) {
}
