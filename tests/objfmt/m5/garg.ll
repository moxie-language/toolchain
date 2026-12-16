target triple = "x86_64-unknown-linux-musleabihf"
@main.data = private constant [4 x i8] c"*\00\00\00"
define i32 @"x.read"(i64 %a, i64 %b, i64 %c, ptr %p) {
bb.entry:
  %v = load i8, ptr %p
  %z = zext i8 %v to i32
  ret i32 %z
}
define i32 @main() {
bb.entry:
  %r = call i32 @"x.read"(i64 1, i64 2, i64 3, ptr @main.data)
  ret i32 %r
}
