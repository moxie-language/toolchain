target triple = "x86_64-unknown-linux-musleabihf"
%st = type {i64, i32, i64}
define %st @"x.abi9callee"(%st %s) {
bb.entry:
  %v = extractvalue %st %s, 0
  %w = insertvalue %st %s, i64 %v, 2
  ret %st %w
}
