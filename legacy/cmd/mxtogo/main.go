// mxtogo is the Moxie to Go transpiler.
//
//	mxtogo ast <dir>    print the loaded package graph and the main package files
//	mxtogo emit <dir>   transpile the package in <dir> to Go under -o
package main

import (
	"flag"
	"fmt"
	"go/format"
	"os"

	"moxie/mxtogo"
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: %s <ast|emit> [flags] <dir>\n", os.Args[0])
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	out := fs.String("o", "", "output directory (emit)")
	verbose := fs.Bool("v", false, "print every loaded package")
	src := fs.Bool("src", false, "print the rewritten source of the main package")
	goos := fs.String("goos", "linux", "target GOOS")
	goarch := fs.String("goarch", "amd64", "target GOARCH")
	target := fs.String("target", "host", "output target: host, wasm, or a tinygo target name")
	test := fs.Bool("test", false, "include _test.mx files and the generated test main")
	all := fs.Bool("all", false, "emit every loaded package (stdlib sweep)")
	fs.Parse(os.Args[2:])
	if fs.NArg() != 1 {
		usage()
	}
	dir := fs.Arg(0)

	if *target == "wasm" && *goos == "linux" && *goarch == "amd64" {
		*goos, *goarch = "js", "wasm"
	}
	var p *mxtogo.Program
	var err error
	if *test {
		p, err = mxtogo.LoadTargetTest(dir, *goos, *goarch, *target)
	} else {
		p, err = mxtogo.LoadTargetNamed(dir, *goos, *goarch, *target)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	p.EmitAll = *all

	switch cmd {
	case "ast":
		for _, pkg := range p.Packages() {
			selected := pkg == p.Main || *verbose
			if !selected {
				continue
			}
			fmt.Printf("package %s (%s) %s\n", pkg.Name, pkg.ImportPath, pkg.Dir)
			for _, f := range pkg.Files {
				fmt.Printf("  %s\n", p.Fset.Position(f.Pos()).Filename)
				if *src {
					if err := format.Node(os.Stdout, p.Fset, f); err != nil {
						fmt.Fprintf(os.Stderr, "print: %v\n", err)
					}
				}
			}
		}
	case "emit":
		if *out == "" {
			fmt.Fprintln(os.Stderr, "mxtogo emit: -o is required")
			os.Exit(1)
		}
		if err := mxtogo.Emit(p, *out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
	}
}
