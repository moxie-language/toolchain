target triple = "x86_64-unknown-linux-musleabihf"
; The reading side: an EXTERNAL thread_local declaration. Addressing this
; RIP-relative resolves the PC32 against the TLS offset (0x0 here) and the
; dereference faults; it must go through %fs with TPOFF32. Every package
; initialiser that reads another package's variable has this shape, which is
; how the self-hosted compiler died in io/fs.init.
@"pkg.V" = external thread_local(initialexec) global i64

define i32 @main() {
bb.entry:
  %p = alloca ptr
  %v = load i64, ptr @"pkg.V"
  %r = trunc i64 %v to i32
  %e = add i32 %r, 2
  ret i32 %e
}
