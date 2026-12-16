target triple = "x86_64-unknown-linux-musleabihf"
@main.g = internal global i64 0
define void @"p.a.main"(ptr %ctx) {
bb.entry:
  %v = load i64, ptr @main.g
  %n = add i64 %v, 1
  store i64 %n, ptr @main.g
  ret void
}
define void @"p.b.main"(ptr %ctx) {
bb.entry:
  %v = load i64, ptr @main.g
  %n = add i64 %v, 2
  store i64 %n, ptr @main.g
  ret void
}
define void @"p.c.main"(ptr %ctx) {
bb.entry:
  %v = load i64, ptr @main.g
  %n = add i64 %v, 3
  store i64 %n, ptr @main.g
  ret void
}
define void @runtime.initAll(ptr %ctx) {
bb.entry:
  call void @"p.a.main"(ptr null)
  call void @"p.b.main"(ptr null)
  call void @"p.c.main"(ptr null)
  ret void
}
define i32 @main() {
bb.entry:
  call void @runtime.initAll(ptr null)
  %v = load i64, ptr @main.g
  %r = trunc i64 %v to i32
  ret i32 %r
}
