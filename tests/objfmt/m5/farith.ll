target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = fadd double 3.500000e+00, 2.500000e+00
  %b = fmul double %a, 2.000000e+00
  %r = fptosi double %b to i32
  ret i32 %r
}
