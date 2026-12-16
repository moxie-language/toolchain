target triple = "x86_64-unknown-linux-musleabihf"
@main.shared = external global i64
declare i32 @"x.a"()
declare i32 @"x.b"()
define i32 @main() {
bb.entry:
  %a = call i32 @"x.a"()
  %b = call i32 @"x.b"()
  %s = add i32 %a, %b
  ret i32 %s
}
