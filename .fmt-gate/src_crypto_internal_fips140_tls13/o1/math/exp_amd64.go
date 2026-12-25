package math

import "moxieout/internal/cpu"

var useFMA bool

var _useFMAChecked bool

func initCheckUseFMA() (out bool) {
	if !_useFMAChecked {
		useFMA = cpu.X86.HasAVX && cpu.X86.HasFMA
		_useFMAChecked = true
	}
	return useFMA
}
