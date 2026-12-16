# deepfield: a deep field of a very large struct

`deepfield.ll` is the `compileCtx` type lifted out of the compiler's own IR
(1,229 characters of struct type, 1,704 bytes laid out) with two constant
expressions added:

    %o = ptrtoint ptr getelementptr (T, ptr null, i32 0, i32 30) to i64   ; 480
    %z = ptrtoint ptr getelementptr (T, ptr null, i32 1) to i64           ; 1704

`main` exits 0 when both match what `llc` computes and non-zero otherwise, so the
two backends can be compared directly:

    llc -O0 -filetype=obj deepfield.ll -o d-llc.o    # exit 0
    mxc-llc deepfield.ll -o d-mxc.o                  # exit 121

So this backend computes a different field offset or a different struct size for
this type, in a three-kilobyte input with no runtime, no arena and no codec. The
same divergence is what the `-canary` build traps on inside
`main.initCompileCtx`, whose stores into this struct land 1,417,848 bytes below
the object.

Reproduce:

    llc -O0 -filetype=obj deepfield.ll -o d-llc.o
    mxc-llc deepfield.ll -o d-mxc.o
    ld.lld -o d-llc.bin $SYSROOT/musl/crt1.o d-llc.o $SYSROOT/musl/lib.a && ./d-llc.bin; echo $?
    ld.lld -o d-mxc.bin $SYSROOT/musl/crt1.o d-mxc.o $SYSROOT/musl/lib.a && ./d-mxc.bin; echo $?
