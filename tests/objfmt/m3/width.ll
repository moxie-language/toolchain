target triple = "x86_64-unknown-linux-musleabihf"
define i16 @"main.half"(i16 %x) {
bb.entry:
  %y = add i16 %x, 1
  ret i16 %y
}
define i32 @main() {
bb.entry:
  %v = call i16 @"main.half"(i16 41)
  %w = zext i16 %v to i32
  %t = trunc i32 %w to i8
  %s = sext i8 %t to i32
  ret i32 %s
}
