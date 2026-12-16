target triple = "x86_64-unknown-linux-musleabihf"
declare {ptr, i64, i64} @"internal/itoa.Itoa"(i32, ptr)
declare {ptr, i64, i64} @"internal/itoa.Uitoa"(i32, ptr)
declare {ptr, i64, i64} @"internal/itoa.Uitox"(i32, ptr)
declare void @"internal/itoa.main"(ptr)
declare void @"internal/byteorder.BEPutUint32"({ptr, i64, i64}, i32, ptr)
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
  %buf = alloca [4 x i8]
  %sl = insertvalue {ptr, i64, i64} undef, ptr %buf, 0
  %sl2 = insertvalue {ptr, i64, i64} %sl, i64 4, 1
  %sl3 = insertvalue {ptr, i64, i64} %sl2, i64 4, 2
  call void @"internal/byteorder.BEPutUint32"({ptr, i64, i64} %sl3, i32 704643072, ptr null)
  %b0p = getelementptr [4 x i8], ptr %buf, i32 0, i32 0
  %b0 = load i8, ptr %b0p
  %b0i = zext i8 %b0 to i32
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
  %okb = icmp eq i32 %b0i, 42
  %ok2 = and i1 %ok, %okb
  %sel = select i1 %ok2, i32 42, i32 1
  call void @exit(i32 %sel)
  ret void
}
