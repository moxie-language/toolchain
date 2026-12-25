package syscall

func forkExecPipe(p []int32) (rerr error) { return Pipe2(p, O_CLOEXEC) }

func acquireForkLock() {
}

func releaseForkLock() {
}
