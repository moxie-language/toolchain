target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %x = trunc i64 62536 to i16
  %a = icmp ult i16 %x, -3000
  %b = icmp ule i16 %x, -3000
  %za = zext i1 %a to i32
  %zb = zext i1 %b to i32
  %t = add i32 %zb, 41
  %s = add i32 %t, %za
  ret i32 %s
}
