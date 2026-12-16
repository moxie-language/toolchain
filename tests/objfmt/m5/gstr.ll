target triple = "x86_64-unknown-linux-musleabihf"
@.str.0 = private constant [6 x i8] c"hello\00"
define i32 @main() {
bb.entry:
  %p = load i8, ptr @.str.0
  %r = zext i8 %p to i32
  ret i32 %r
}
