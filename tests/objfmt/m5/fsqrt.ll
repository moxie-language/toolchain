target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = call double @llvm.sqrt.f64(double 1.764000e+03)
  %r = fptosi double %a to i32
  ret i32 %r
}
