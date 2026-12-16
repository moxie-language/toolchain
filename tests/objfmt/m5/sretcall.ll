target triple = "x86_64-unknown-linux-musleabihf"
%v = type {i64, i64}

; A MEMORY-class return whose function is NOT a leaf: `wrap` calls `mk` before
; it writes its own result, and the call clobbers RDI - the register the hidden
; result pointer arrives in. A backend that stores the result through the live
; RDI writes it into whatever the callee left there (array.At under
; os.runtime_args in the self-hosted compiler), so the caller reads a buffer it
; never had written.
define hidden %v @mk(i64 %x) {
bb.entry:
  %r0 = insertvalue %v undef, i64 %x, 0
  %r1 = insertvalue %v %r0, i64 1, 1
  ret %v %r1
}

define hidden %v @wrap(i64 %y) {
bb.entry:
  %w = call %v @mk(i64 %y)
  %a = extractvalue %v %w, 0
  %b = extractvalue %v %w, 1
  %s = add i64 %a, %b
  %d = add i64 %s, %s
  %o0 = insertvalue %v undef, i64 %d, 0
  %o1 = insertvalue %v %o0, i64 %d, 1
  ret %v %o1
}

define i32 @main() {
bb.entry:
  %m = call %v @wrap(i64 20)
  %x = extractvalue %v %m, 0
  %r = trunc i64 %x to i32
  ret i32 %r
}
