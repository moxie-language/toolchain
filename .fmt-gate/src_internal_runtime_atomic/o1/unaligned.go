package atomic

import "moxieout/moxierun"

func panicUnaligned() { moxierun.Fatal(moxierun.Lit("unaligned 64-bit atomic operation")) }
