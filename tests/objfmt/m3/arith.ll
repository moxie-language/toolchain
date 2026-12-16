target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %a = add i32 40, 2
  %b = mul i32 %a, 2
  %c = sub i32 %b, 40
  %d = and i32 %c, 255
  %e = xor i32 %d, 0
  ret i32 %e
}
