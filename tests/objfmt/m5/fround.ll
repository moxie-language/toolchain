target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = call double @llvm.floor.f64(double -4.250000e+00)
  %b = fptosi double %a to i32
  %c = call double @llvm.ceil.f64(double 4.625000e+01)
  %d = fptosi double %c to i32
  %s = add i32 %b, %d
  ret i32 %s
}
