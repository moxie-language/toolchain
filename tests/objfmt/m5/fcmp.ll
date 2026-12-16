target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %c = fcmp olt double 1.500000e+00, 2.500000e+00
  %r = zext i1 %c to i32
  %s = mul i32 %r, 42
  ret i32 %s
}
