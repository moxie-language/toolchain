target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = call double @llvm.fma.f64(double 2.000000e+00, double 3.000000e+00, double 3.600000e+01)
  %r = fptosi double %a to i32
  ret i32 %r
}
