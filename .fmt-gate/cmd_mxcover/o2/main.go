package main

import (
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/os"

	"moxieout/moxielang.dev/pkg/mxcover"
)

func main() {
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-moxierun.Shutdown():
				return
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
				}
			}
		}
	}

	args := os.Args
	_ = args
	if int32(len(args)) < 3 {
		fmt.Println(moxierun.AsStringer(moxierun.Lit("usage: mxcover <sites.json> <counts> [path-prefix]")))
		os.Exit(2)
	}
	prefix := moxierun.Lit("")
	_ = prefix
	if int32(len(args)) > 3 {
		prefix = []byte(args[3])
	}
	out, errText := mxcover.Report([]byte(args[1]), []byte(args[2]), prefix)
	_ = out
	_ = errText
	if int32(len(errText)) != 0 {
		fmt.Println(moxierun.AsStringer(moxierun.Concat(moxierun.Lit("mxcover: "), []byte(errText))))
		os.Exit(1)
	}
	fmt.Print(moxierun.AsStringer(out))
}
