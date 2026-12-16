target triple = "x86_64-unknown-linux-musleabihf"
declare i32 @"x.ca"()
declare i32 @"x.cb"()
define i32 @main() {
bb.entry:
  %x = call i32 @"x.ca"()
  %y = call i32 @"x.cb"()
  %s = add i32 %x, %y
  %r = mul i32 %s, 14
  ret i32 %r
}
