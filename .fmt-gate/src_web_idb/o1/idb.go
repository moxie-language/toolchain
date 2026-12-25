package idb

import "moxieout/moxierun"

func SetEncKey(hexKey []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func Open(fn func()) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func SaveEvent(eventJSON []byte, fn func(bool)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func QueryEvents(filterJSON []byte, fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func SaveDM(dmJSON []byte, fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func QueryDMs(peer []byte, limit int32, until int64, fn func([]byte)) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func GetConversationList(fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func ClearDMsByPeer(peer []byte, fn func()) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func SetVersion(v []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func MlsSaveGroup(groupIDHex []byte, stateBase64 []byte, fn func()) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func MlsLoadGroup(groupIDHex []byte, fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func MlsListGroups(fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func MlsSaveKPP(kppBase64 []byte, fn func()) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func MlsLoadKPP(fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func KVGet(store []byte, key []byte, fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func KVPut(store []byte, key []byte, value []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func KVGetAll(store []byte, each func([]byte, []byte), done func()) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}
