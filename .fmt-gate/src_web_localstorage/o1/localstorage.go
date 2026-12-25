package localstorage

import "moxieout/moxierun"

func GetItem(key []byte) (s []byte) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func SetItem(key []byte, value []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func RemoveItem(key []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }
