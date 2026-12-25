package user

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

var userImplemented = true

var groupImplemented = true

var groupListImplemented = true

type User struct {
	Uid      []byte
	Gid      []byte
	Username []byte
	Name     []byte
	HomeDir  []byte
}

type Group struct {
	Gid  []byte
	Name []byte
}

type UnknownUserIdError int32

func (e UnknownUserIdError) Error() (rs string) {
	return string(moxierun.Concat(moxierun.Lit("user: unknown userid "), []byte(strconv.Itoa(int32(e)))))
}

func (e UnknownUserIdError) String() (rs string) { return string(e.Error()) }

type UnknownUserError []byte

func (e UnknownUserError) Error() (rs string) {
	return string(moxierun.Concat(moxierun.Lit("user: unknown user "), []byte(e)))
}

func (e UnknownUserError) String() (rs string) { return string(e.Error()) }

type UnknownGroupIdError []byte

func (e UnknownGroupIdError) Error() (rs string) {
	return string(moxierun.Concat(moxierun.Lit("group: unknown groupid "), []byte(e)))
}

func (e UnknownGroupIdError) String() (rs string) { return string(e.Error()) }

type UnknownGroupError []byte

func (e UnknownGroupError) Error() (rs string) {
	return string(moxierun.Concat(moxierun.Lit("group: unknown group "), []byte(e)))
}

func (e UnknownGroupError) String() (rs string) { return string(e.Error()) }

//mxtogo:generated stringer
func (v User) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Group) String() string {
	return string(moxierun.Render(v))
}
