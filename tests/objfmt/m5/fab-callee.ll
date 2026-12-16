target triple = "x86_64-unknown-linux-musleabihf"
define double @"x.fcallee"(double %a, i64 %k) {
bb.entry:
  %b = fadd double %a, 1.000000e+00
  ret double %b
}
