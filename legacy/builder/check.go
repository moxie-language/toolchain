package builder

import (
	"fmt"
	"go/types"

	"moxie/compiler"
	"moxie/compileopts"
	"moxie/goenv"
	"moxie/loader"
)

// Check type-checks a package and everything it imports without generating code.
//
// The build command stops at the first error it cannot continue past, and the error it
// prints is the first of a package's list. A checker exists to report the whole list: this
// loads the package graph, runs the type checker over it, and prints every diagnostic it
// collected as file:line:column: message. Nothing is emitted and no binary is written.
func Check(pkgName string, config *compileopts.Config) error {
	_, _, sizeLevel := config.OptLevel()
	compilerConfig := &compiler.Config{
		Triple:          config.Triple(),
		CPU:             config.CPU(),
		Features:        config.Features(),
		ABI:             config.ABI(),
		GOOS:            config.GOOS(),
		GOARCH:          config.GOARCH(),
		BuildMode:       config.BuildMode(),
		CodeModel:       config.CodeModel(),
		RelocationModel: config.RelocationModel(),
		SizeLevel:       sizeLevel,
		MoxieVersion:    goenv.Version(),

		Scheduler:          config.Scheduler(),
		AutomaticStackSize: false,
		DefaultStackSize:   config.StackSize(),
		MaxStackAlloc:      config.MaxStackAlloc(),
		Debug:              config.Options.Debug,
		Nobounds:           config.Options.Nobounds,
		Cover:              config.Options.Cover,
		PanicStrategy:      config.PanicStrategy(),
		StandaloneRuntime:  config.IsStandaloneRuntime(),
		NoMainArena:        config.NoMainArena(),
		NoSov:              config.NoSov(),
		NoSovNotes:         config.NoSovNotes(),
	}

	machine, err := compiler.NewTargetMachine(compilerConfig)
	if err != nil {
		return err
	}
	defer machine.Dispose()

	lprogram, err := loader.Load(config, pkgName, types.Config{Sizes: compiler.Sizes(machine)})
	if err != nil {
		return err
	}
	err = lprogram.Parse()
	if err == nil {
		return nil
	}
	// A loader.Errors carries the whole list; anything else is a single failure.
	if list, ok := err.(loader.Errors); ok {
		for _, e := range list.Errs {
			fmt.Println(e.Error())
		}
		return fmt.Errorf("%d errors", len(list.Errs))
	}
	fmt.Println(err.Error())
	return err
}

var _ = goenv.Version
