target triple = "x86_64-unknown-linux-musleabihf"
@msg = private constant [1 x i8] c"."
declare void @exit(i32)
define i32 @main() {
bb:
  %o = ptrtoint ptr getelementptr ({ptr, i32, i64, i64, ptr, {ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, {ptr, i64, i64}, {ptr, i64, i64}, ptr, ptr, ptr, {ptr, i64, i64}, {ptr, i64, i64}, ptr, {ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, ptr, ptr, ptr, {ptr, i64, i64}, ptr, {ptr, i64, i64}, {ptr, i64, i64}, ptr, {ptr, i64, i64}, {ptr, i64, i64}, i32, ptr, ptr, {ptr, i64, i64}, {ptr, i64, i64}, ptr, ptr, ptr, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, i1, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, ptr, i32, ptr, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, ptr, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, ptr, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, ptr, i64, i64, {ptr, i64, i64}, i1, i1, i64, i32, {ptr, i64, i64}, {ptr, i64, i64}, i64, i32, i64, {ptr, i64, i64}, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, ptr, ptr, {{ptr, i64, i64}, i32}, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, {ptr, i64, i64}, i32, i64, ptr, ptr, {ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, ptr, i64, ptr, {ptr, i64, i64}, ptr, ptr, i32}, ptr null, i32 0, i32 30) to i64
  %z = ptrtoint ptr getelementptr ({ptr, i32, i64, i64, ptr, {ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, {ptr, i64, i64}, {ptr, i64, i64}, ptr, ptr, ptr, {ptr, i64, i64}, {ptr, i64, i64}, ptr, {ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, ptr, ptr, ptr, {ptr, i64, i64}, ptr, {ptr, i64, i64}, {ptr, i64, i64}, ptr, {ptr, i64, i64}, {ptr, i64, i64}, i32, ptr, ptr, {ptr, i64, i64}, {ptr, i64, i64}, ptr, ptr, ptr, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, i1, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, ptr, i32, ptr, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, ptr, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, ptr, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, ptr, i64, i64, {ptr, i64, i64}, i1, i1, i64, i32, {ptr, i64, i64}, {ptr, i64, i64}, i64, i32, i64, {ptr, i64, i64}, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, ptr, ptr, {{ptr, i64, i64}, i32}, {{ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, i32, i32}, {ptr, i64, i64}, i32, i64, ptr, ptr, {ptr, i64, i64}, {ptr, i64, i64}, {ptr, i64, i64}, ptr, i64, ptr, {ptr, i64, i64}, ptr, ptr, i32}, ptr null, i32 1) to i64
  %d1 = sub i64 %o, 480
  %d2 = sub i64 %z, 1704
  %a = or i64 %d1, %d2
  %t = trunc i64 %a to i32
  %and = and i32 %t, 255
  call void @exit(i32 %and)
  ret i32 0
}
