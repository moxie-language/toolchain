target triple = "x86_64-unknown-linux-musleabihf"
@.str.a = private constant [3 x i8] c"abc"
@.str.b = private constant [3 x i8] c"abc"
@.str.c = private constant [3 x i8] c"abd"
declare i1 @runtime.stringEqual({ptr, i64, i64}, {ptr, i64, i64}, ptr)
declare void @exit(i32)
define void @runtime.initAll(ptr %ctx) {
bb.entry:
  ret void
}
define void @moxie_scanstack(i64 %a, i64 %b) {
bb.entry:
  ret void
}
define void @"main.main"(ptr %ctx) {
bb.entry:
  %eq = call i1 @runtime.stringEqual({ptr, i64, i64} { ptr @.str.a, i64 3, i64 3 }, {ptr, i64, i64} { ptr @.str.b, i64 3, i64 3 }, ptr null)
  %ne = call i1 @runtime.stringEqual({ptr, i64, i64} { ptr @.str.a, i64 3, i64 3 }, {ptr, i64, i64} { ptr @.str.c, i64 3, i64 3 }, ptr null)
  %eqi = zext i1 %eq to i32
  %nei = zext i1 %ne to i32
  %ok = sub i32 %eqi, %nei
  %r = mul i32 %ok, 42
  call void @exit(i32 %r)
  ret void
}
