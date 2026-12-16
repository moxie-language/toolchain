target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = fneg double 4.000000e+01
  %b = fadd double %a, 8.200000e+01
  %r = fptosi double %b to i32
  ret i32 %r
}
