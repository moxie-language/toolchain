target triple = "x86_64-unknown-linux-musleabihf"

; A three-word aggregate parameter unpacked into a nested call's integer
; arguments - the shape `syscall.Read(fd int32, p []byte)` has when it calls
; Syscall(SYS_READ, fd, &p[0], len(p)). If the leaf order or the nested
; shuffle is wrong the callee sees a LENGTH where the pointer belongs, which is
; what the self-hosted compiler did (syscall.Read #2 arrived with buf=0x200).
define hidden i64 @g(i64 %a, i64 %b, i64 %c, i64 %d) {
bb.entry:
  %bz = and i64 %b, 0
  %c10 = mul i64 %c, 10
  %x = add i64 %a, %bz
  %y = add i64 %x, %c10
  %z = add i64 %y, %d
  ret i64 %z
}

define hidden i64 @f(i32 %fd, {ptr, i64, i64} %s) {
bb.entry:
  %p = extractvalue {ptr, i64, i64} %s, 0
  %l = extractvalue {ptr, i64, i64} %s, 1
  %c = extractvalue {ptr, i64, i64} %s, 2
  %pi = ptrtoint ptr %p to i64
  %r = call i64 @g(i64 1, i64 %pi, i64 %l, i64 %c)
  ret i64 %r
}

define i32 @main() {
bb.entry:
  %buf = alloca [8 x i8]
  %s0 = insertvalue {ptr, i64, i64} undef, ptr %buf, 0
  %s1 = insertvalue {ptr, i64, i64} %s0, i64 3, 1
  %s2 = insertvalue {ptr, i64, i64} %s1, i64 5, 2
  %r = call i64 @f(i32 7, {ptr, i64, i64} %s2)
  %t = trunc i64 %r to i32
  %e = add i32 %t, 6
  ret i32 %e
}
