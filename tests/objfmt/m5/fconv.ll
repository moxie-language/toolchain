target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %d = sitofp i32 40 to double
  %e = fadd double %d, 2.000000e+00
  %r = fptosi double %e to i32
  ret i32 %r
}
