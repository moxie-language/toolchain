target triple = "x86_64-unknown-linux-musleabihf"
%d3 = type { i64, i64, i64 }
%d4 = type { i64, i64, i64, i64 }
%d5 = type { i64, i64, i64, i64, i64 }
%d6 = type { i64, i64, i64, i64, i64, i64 }
%mix = type { i64, double }
%mix3 = type { i64, double, i64 }
define %d3 @r3() { ret %d3 zeroinitializer }
define %d4 @r4() { ret %d4 zeroinitializer }
define %d5 @r5() { ret %d5 zeroinitializer }
define %d6 @r6() { ret %d6 zeroinitializer }
define %mix @rm() { ret %mix zeroinitializer }
define %mix3 @rm3() { ret %mix3 zeroinitializer }
define i64 @a3(%d3 %x) { ret i64 0 }
define i64 @a4(%d4 %x) { ret i64 0 }
define i64 @a5(%d5 %x) { ret i64 0 }
define i64 @a6(%d5 %x, %d5 %y) { ret i64 0 }
define i64 @am(%mix %x) { ret i64 0 }
define i64 @am3(%mix3 %x) { ret i64 0 }
