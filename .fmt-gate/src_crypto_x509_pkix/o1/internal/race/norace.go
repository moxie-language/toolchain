package race

import (
	"moxieout/internal/abi"
	"unsafe"
)

var Enabled = false

func Acquire(addr unsafe.Pointer) {
}

func Release(addr unsafe.Pointer) {
}

func ReleaseMerge(addr unsafe.Pointer) {
}

func Disable() {
}

func Enable() {
}

func Read(addr unsafe.Pointer) {
}

func ReadPC(addr unsafe.Pointer, callerpc uintptr, pc uintptr) {
}

func ReadObjectPC(t *abi.Type, addr unsafe.Pointer, callerpc uintptr, pc uintptr) {
}

func Write(addr unsafe.Pointer) {
}

func WritePC(addr unsafe.Pointer, callerpc uintptr, pc uintptr) {
}

func WriteObjectPC(t *abi.Type, addr unsafe.Pointer, callerpc uintptr, pc uintptr) {
}

func ReadRange(addr unsafe.Pointer, n int32) {
}

func WriteRange(addr unsafe.Pointer, n int32) {
}

func Errors() (out int32) { return 0 }
