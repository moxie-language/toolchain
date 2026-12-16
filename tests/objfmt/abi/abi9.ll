target triple = "x86_64-unknown-linux-musleabihf"
%big = type { i64, i64, i64, i64 }
define %big @sf(i64 %a, i64 %b, i64 %c, i64 %d, i64 %e, i64 %f) {
  %s = insertvalue %big undef, i64 %a, 0
  %t = insertvalue %big %s, i64 %f, 3
  ret %big %t
}
