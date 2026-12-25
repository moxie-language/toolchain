package user

import "moxieout/moxierun"

var userFile = moxierun.Lit("/etc/passwd")

var groupFile = moxierun.Lit("/etc/group")

var colon = moxierun.Lit(":")

func Current() (ruser *User, rerr error) { return userCacheHolder.get() }

type userCache struct {
	done bool
	u    *User
	err  error
}

var userCacheHolder *userCache

func init() { userCacheHolder = &userCache{} }

func (c *userCache) get() (ruser *User, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: user.(*userCache).get called on nil"))
	}
	if !c.done {
		c.done = true
		c.u, c.err = current()
	}
	if c.err != nil {
		return nil, c.err
	}
	u := *c.u
	_ = u
	return &u, nil
}

func Lookup(username []byte) (ruser *User, rerr error) {
	if u, err := Current(); err == nil && moxierun.BytesEqual([]byte(u.Username), []byte(username)) {
		return u, err
	}
	return lookupUser(username)
}

func LookupId(uid []byte) (ruser *User, rerr error) {
	if u, err := Current(); err == nil && moxierun.BytesEqual([]byte(u.Uid), []byte(uid)) {
		return u, err
	}
	return lookupUserId(uid)
}

func LookupGroup(name []byte) (rgroup *Group, rerr error) {
	return lookupGroup(name)
}

func LookupGroupId(gid []byte) (rgroup *Group, rerr error) {
	return lookupGroupId(gid)
}

func (u *User) GroupIds() (rss [][]byte, rerr error) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: user.(*User).GroupIds called on nil"))
	}
	return listGroups(u)
}
//mxtogo:generated stringer
func (v userCache) String() string {
	return string(moxierun.Render(v))
}
