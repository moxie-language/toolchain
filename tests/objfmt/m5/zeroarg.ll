target triple = "x86_64-unknown-linux-musleabihf"

; `zeroinitializer` as an aggregate argument. It parses as an integer constant,
; so a frame-scratch sizing pass that only counts aggregate operands misses it
; and the zero fill lands at rbp+0 - over the saved frame pointer and the return
; address. The self-hosted compiler died there, in main.initCompileCtx, for
; exactly this shape: `stringEqual(s, zeroinitializer)`.
define hidden i64 @take({ptr, i64, i64} %s) {
bb.entry:
  %l = extractvalue {ptr, i64, i64} %s, 1
  %c = extractvalue {ptr, i64, i64} %s, 2
  %x = add i64 %l, %c
  ret i64 %x
}

define i32 @main() {
bb.entry:
  %r = call i64 @take({ptr, i64, i64} zeroinitializer)
  %e = trunc i64 %r to i32
  %s = add i32 %e, 42
  ret i32 %s
}
