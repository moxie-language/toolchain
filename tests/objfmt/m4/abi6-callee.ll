target triple = "x86_64-unknown-linux-musleabihf"
define double @"x.abi6callee"(double %a, double %b, double %c, double %d, double %e, double %f, double %g, double %h, double %i) {
bb.entry:
  %s1 = fadd double %a, %b
  %s2 = fadd double %s1, %c
  %s3 = fadd double %s2, %d
  %s4 = fadd double %s3, %e
  %s5 = fadd double %s4, %f
  %s6 = fadd double %s5, %g
  %s7 = fadd double %s6, %h
  %s8 = fadd double %s7, %i
  ret double %s8
}
