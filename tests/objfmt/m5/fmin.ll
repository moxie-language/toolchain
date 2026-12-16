target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = call double @llvm.minnum.f64(double 3.000000e+00, double 4.000000e+00)
  %b = call double @llvm.maxnum.f64(double 4.000000e+01, double 3.900000e+01)
  %c = call double @llvm.copysign.f64(double 1.000000e+00, double -1.000000e+00)
  %d = fadd double %a, %b
  %e = fadd double %d, %c
  %r = fptosi double %e to i32
  ret i32 %r
}
