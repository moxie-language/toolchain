package dom

import "moxieout/moxierun"

func Body() (e Element) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }

func CreateElement(tag []byte) (e Element) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func CreateTextNode(text []byte) (e Element) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func GetElementById(id []byte) (e Element) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func QuerySelector(sel []byte) (e Element) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func QuerySelectorFrom(root Element, sel []byte) (e Element) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func RemoveAttribute(el Element, name []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func GetAttribute(el Element, name []byte) (s []byte) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func AppendChild(parent Element, child Element) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func RemoveChild(parent Element, child Element) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func Remove(el Element) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func SetAttribute(el Element, name []byte, value []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func SetTextContent(el Element, text []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func SetInnerHTML(el Element, html []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func SetStyle(el Element, prop []byte, value []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func AddClass(el Element, cls []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func RemoveClass(el Element, cls []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func Focus(el Element) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func SetProperty(el Element, prop []byte, value []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func GetProperty(el Element, prop []byte) (s []byte) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func BoundingClientLeft(el Element) (n int32) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func GetBoundingRect(el Element, fn func(int32, int32, int32, int32, int32, int32)) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func GetViewportHeight() (n int32) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func GetViewportWidth() (n int32) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func RegisterCallback(fn func()) (n int32) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func ReleaseCallback(id int32) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func AddEventListener(el Element, event []byte, callbackId int32) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func AddSelfEventListener(el Element, event []byte, callbackId int32) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func AddEnterKeyListener(el Element, callbackId int32) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func OnKeydown(el Element, fn func([]byte, func())) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func InsertMentionChip(el Element, charCount int32, npub []byte, name []byte, pic []byte) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func RemoveEventListener(el Element, event []byte, callbackId int32) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func ObserveResize(el Element, callbackId int32) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func UnobserveResize(el Element) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func RequestAnimationFrame(fn func()) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func SetTimeout(fn func(), ms int32) (n int32) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func ClearTimeout(id int32) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func FirstChild(el Element) (e Element) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func FirstElementChild(el Element) (e Element) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func NextSibling(el Element) (e Element) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func InsertBefore(parent Element, newChild Element, refChild Element) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func ReleaseElement(el Element) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func ReleaseAll(ids []int32) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func ReleaseChildren(el Element) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func FetchText(url []byte, fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func FetchRelayInfo(url []byte, fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func IDBSetEncKey(hexKey []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func IDBGet(store []byte, key []byte, fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func IDBPut(store []byte, key []byte, value []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func IDBGetAll(store []byte, fn func([]byte, []byte), done func()) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func PrefersDark() (ok bool) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }

func ConsoleLog(msg []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func Confirm(msg []byte) (ok bool) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func PostToSW(msg []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func OnSWMessage(fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func PushState(path []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func ReplaceState(path []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func Back() { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func LocationReload() { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func LocationAssign(url []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func HardRefresh() { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func ClearStoragePrefix(prefix []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func TimezoneOffsetSeconds() (n int32) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func ReadClipboard(fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func WriteClipboard(text []byte, fn func(bool)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func WritePrimarySelection(text []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func CopyImageToClipboard(el Element, fn func(bool)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func WindowOpen(url []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func EncodeURIComponent(s []byte) (sv []byte) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
	panic("moxie: unreachable")
}

func GetPath() (s []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }

func GetHash() (s []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }

func Hostname() (s []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }

func Port() (s []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }

func UserAgent() (s []byte) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }

func OnPopState(fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func InterceptInternalLinks(fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func PickFileText(accept []byte, fn func([]byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func DownloadText(filename []byte, content []byte, mimeType []byte) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func OnPullRefresh(el Element, indicator Element, fn func()) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func NowSeconds() (n int64) { moxierun.Fatal(moxierun.Lit("jsbridge")); panic("moxie: unreachable") }

func PickFileBase64(accept []byte, fn func([]byte, []byte)) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}

func OnPasteImage(el Element, fn func([]byte, []byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func OnDropImage(el Element, fn func([]byte, []byte)) { moxierun.Fatal(moxierun.Lit("jsbridge")) }

func FetchPutBlobBase64(url []byte, base64data []byte, contentType []byte, authHeader []byte, fn func([]byte)) {
	moxierun.Fatal(moxierun.Lit("jsbridge"))
}
