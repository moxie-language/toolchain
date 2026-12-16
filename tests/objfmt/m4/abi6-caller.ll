target triple = "x86_64-unknown-linux-musleabihf"
declare double @"x.abi6callee"(double, double, double, double, double, double, double, double, double)
define i32 @main() {
bb.entry:
  %r = call double @"x.abi6callee"(double 1.000000e+00, double 2.000000e+00, double 3.000000e+00, double 4.000000e+00, double 5.000000e+00, double 6.000000e+00, double 7.000000e+00, double 8.000000e+00, double 9.000000e+00)
  %i = fptosi double %r to i32
  ret i32 %i
}
