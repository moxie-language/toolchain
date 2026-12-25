package interrupt

type State uintptr

func Disable() (state State) { return 0 }

func Restore(state State) {
}

func In() (r0 bool) {

	return false
}
