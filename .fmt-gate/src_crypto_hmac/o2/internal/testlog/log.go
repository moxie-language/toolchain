package testlog

import "moxieout/moxierun"

type Interface interface {
	Getenv(key []byte)
	Stat(file []byte)
	Open(file []byte)
	Chdir(dir []byte)
}

var logger *Interface

func SetLogger(impl Interface) { initSetLogger(impl) }

func initSetLogger(impl Interface) {
	if logger != nil {
		moxierun.Fatal(moxierun.Lit("testlog: SetLogger must be called only once"))
	}
	logger = &impl
}

func Logger() (log Interface) {
	if logger == nil {
		return nil
	}
	return *logger
}

func Getenv(name []byte) {
	if log := Logger(); log != nil {
		log.Getenv(name)
	}
}

func Open(name []byte) {
	if log := Logger(); log != nil {
		log.Open(name)
	}
}

func Stat(name []byte) {
	if log := Logger(); log != nil {
		log.Stat(name)
	}
}
