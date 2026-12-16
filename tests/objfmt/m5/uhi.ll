target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %f = uitofp i64 -9223372036854775808 to double
  %u = fptoui double %f to i64
  %s = lshr i64 %u, 63
  %t = trunc i64 %s to i32
  %r = mul i32 42, %t
  ret i32 %r
}
