target triple = "x86_64-unknown-linux-musleabihf"
define {double, double, double, double} @"x.abi5callee"(double %a, double %b, double %c, double %d) {
bb.entry:
  %x = insertvalue {double, double, double, double} undef, double %a, 0
  %y = insertvalue {double, double, double, double} %x, double %b, 1
  %z = insertvalue {double, double, double, double} %y, double %c, 2
  %w = insertvalue {double, double, double, double} %z, double %d, 3
  ret {double, double, double, double} %w
}
