target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = fadd float 2.000000e+01, 2.200000e+01
  %b = fptosi float %a to i32
  ret i32 %b
}
