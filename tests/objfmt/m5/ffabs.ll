target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = call double @llvm.fabs.f64(double -4.200000e+01)
  %r = fptosi double %a to i32
  ret i32 %r
}
