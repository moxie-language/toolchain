target triple = "x86_64-unknown-linux-musleabihf"
define {double, double, double} @"x.abi4callee"(double %a, double %b, double %c) {
bb.entry:
  %x = insertvalue {double, double, double} undef, double %a, 0
  %y = insertvalue {double, double, double} %x, double %b, 1
  %z = insertvalue {double, double, double} %y, double %c, 2
  ret {double, double, double} %z
}
