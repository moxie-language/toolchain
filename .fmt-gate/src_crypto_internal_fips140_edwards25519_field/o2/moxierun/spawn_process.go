//go:build !js

package moxierun

import (
	"os"
	"os/exec"
	"strings"
	"sync"
)

var entryOnce sync.Once
var entryName string

// EntryArg returns the value of --moxie-entry, or "" for a normal run.
func EntryArg() string {
	entryOnce.Do(func() {
		for _, a := range os.Args[1:] {
			if strings.HasPrefix(a, "--moxie-entry=") {
				entryName = strings.TrimPrefix(a, "--moxie-entry=")
			}
		}
	})
	return entryName
}

// SpawnProcess starts the same binary as a separate domain running entry. The
// breaker closes when the child exits. The channel transport is added on top
// of this in the stdio frame pump.
func SpawnProcess(entry string) chan struct{} {
	exe, err := os.Executable()
	if err != nil {
		Fatal(err)
	}
	cmd := exec.Command(exe, "--moxie-entry="+entry)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	if err := cmd.Start(); err != nil {
		Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	return done
}
