target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %f = uitofp i64 42 to double
  %u = fptoui double %f to i64
  %r = trunc i64 %u to i32
  ret i32 %r
}
