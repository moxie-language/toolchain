target triple = "x86_64-unknown-linux-musleabihf"
declare {double, double, double, double} @"x.abi5callee"(double, double, double, double)
define i32 @main() {
bb.entry:
  %r = call {double, double, double, double} @"x.abi5callee"(double 1.000000e+01, double 1.100000e+01, double 1.200000e+01, double 9.000000e+00)
  %a = extractvalue {double, double, double, double} %r, 0
  %b = extractvalue {double, double, double, double} %r, 1
  %c = extractvalue {double, double, double, double} %r, 2
  %d = extractvalue {double, double, double, double} %r, 3
  %s = fadd double %a, %b
  %t = fadd double %s, %c
  %u = fadd double %t, %d
  %i = fptosi double %u to i32
  ret i32 %i
}
