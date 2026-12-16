target triple = "x86_64-unknown-linux-musleabihf"
declare double @"x.fcallee"(double, i64)
define i32 @main() {
bb.entry:
  %r = call double @"x.fcallee"(double 4.000000e+00, i64 0)
  %i = fptosi double %r to i32
  ret i32 %i
}
