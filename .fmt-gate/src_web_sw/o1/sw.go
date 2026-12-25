package sw

import "moxieout/moxierun"

func OnInstall(fn func(Event)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func OnActivate(fn func(Event)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func OnFetch(fn func(Event)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func OnMessage(fn func(Event)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func WaitUntil(event Event, fn func(done func())) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func RespondWith(event Event, resp Response) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func RespondWithNetwork(event Event) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func RespondWithCacheFirst(event Event) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func RespondWithNetworkFirst(event Event) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func RespondWithProxyCache(event Event) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func PruneProxyCache(maxAgeMs int64, fn func()) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func GetRequestURL(event Event) (s []byte) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func GetRequestPath(event Event) (s []byte) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func GetMessageData(event Event) (s []byte) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func GetMessageClientID(event Event) (s []byte) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func Origin() (s []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }

func SkipWaiting() { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func ClaimClients(done func()) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func MatchClients(fn func(Client)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func PostMessage(client Client, msg []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func PostMessageJSON(client Client, json []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func GetClientByID(id []byte, fn func(Client, bool)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func Navigate(client Client, url []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func CacheOpen(name []byte, fn func(Cache)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func CacheAddAll(cache Cache, urls [][]byte, done func()) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func CacheFromManifests(cache Cache, staticFiles [][]byte, done func()) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func CachePut(cache Cache, url []byte, resp Response, done func()) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func CacheMatch(url []byte, fn func(Response)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func CacheDelete(name []byte, done func()) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func Fetch(url []byte, fn func(Response, bool)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func FetchAll(urls [][]byte, onEach func(int32, Response, bool), onDone func()) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func ResponseOK(resp Response) (ok bool) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func SSEConnect(url []byte, onMessage func([]byte)) (s SSE) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func SSEClose(id SSE) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func SetTimeout(ms int32, fn func()) (t Timer) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func ClearTimeout(t Timer) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func NowSeconds() (n int64) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }

func NowMillis() (n int64) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }

func Log(msg []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }
