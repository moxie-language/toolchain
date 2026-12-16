target triple = "x86_64-unknown-linux-musleabihf"
; The defining side of a cross-module thread_local global. Its value in the
; final link is an OFFSET within .tdata, not an address.
@"pkg.V" = hidden thread_local(initialexec) global i64 40
