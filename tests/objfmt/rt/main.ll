target triple = "x86_64-unknown-linux-musleabihf"
@.num = private constant [2 x i8] c"42"
declare i1 @runtime.stringEqual({ptr, i64, i64}, {ptr, i64, i64}, ptr)
declare {ptr, i64, i64} @"internal/itoa.Itoa"(i32, ptr)
declare {ptr, i64, i64} @"internal/itoa.Uitoa"(i32, ptr)
declare {ptr, i64, i64} @"internal/itoa.Uitox"(i32, ptr)
declare void @"internal/itoa.main"(ptr)
declare void @exit(i32)
define void @runtime.initAll(ptr %ctx) {
bb.entry:
  call void @"internal/itoa.main"(ptr null)
  ret void
}
define void @moxie_scanstack(i64 %a, i64 %b) {
bb.entry:
  ret void
}
define void @"main.main"(ptr %ctx) {
bb.entry:
  %a = call {ptr, i64, i64} @"internal/itoa.Itoa"(i32 42, ptr null)
  %la = extractvalue {ptr, i64, i64} %a, 1
  %b = call {ptr, i64, i64} @"internal/itoa.Uitoa"(i32 42, ptr null)
  %lb = extractvalue {ptr, i64, i64} %b, 1
  %c = call {ptr, i64, i64} @"internal/itoa.Uitox"(i32 42, ptr null)
  %lc = extractvalue {ptr, i64, i64} %c, 1
  %ta = trunc i64 %la to i32
  %tb = trunc i64 %lb to i32
  %tc = trunc i64 %lc to i32
  %s1 = add i32 %ta, %tb
  %s2 = add i32 %s1, %tc
  %ok = icmp eq i32 %s2, 8
  %eq = call i1 @runtime.stringEqual({ptr, i64, i64} %a, {ptr, i64, i64} { ptr @.num, i64 2, i64 2 }, ptr null)
  %both = and i1 %ok, %eq
  %sel = select i1 %both, i32 42, i32 1
  call void @exit(i32 %sel)
  ret void
}
