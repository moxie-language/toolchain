target triple = "x86_64-unknown-linux-musleabihf"
declare {double, double, double} @"x.abi4callee"(double, double, double)
define i32 @main() {
bb.entry:
  %r = call {double, double, double} @"x.abi4callee"(double 1.000000e+01, double 2.000000e+01, double 1.200000e+01)
  %a = extractvalue {double, double, double} %r, 0
  %b = extractvalue {double, double, double} %r, 1
  %c = extractvalue {double, double, double} %r, 2
  %s = fadd double %a, %b
  %t = fadd double %s, %c
  %i = fptosi double %t to i32
  ret i32 %i
}
