target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = fdiv double 8.400000e+01, 2.000000e+00
  %r = fptosi double %a to i32
  ret i32 %r
}
