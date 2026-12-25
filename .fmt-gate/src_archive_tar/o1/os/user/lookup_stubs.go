package user

import (
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/strconv"
)

var userBuffer int32 = 0

var groupBuffer int32 = 0

func current() (ruser *User, rerr error) {
	uid := []byte(currentUID())
	_ = uid

	u, err := lookupUserId(uid)
	_ = u
	_ = err
	if err == nil {
		return u, nil
	}
	homeDir, _ := os.UserHomeDir()
	_ = homeDir
	u = &User{Uid: []byte(uid), Gid: []byte(currentGID()), Username: []byte(os.Getenv(moxierun.Lit("USER"))), Name: moxierun.Lit(""), HomeDir: []byte(homeDir)}

	if int32(len(u.Uid)) != 0 && int32(len(u.Username)) != 0 && int32(len(u.HomeDir)) != 0 {
		return u, nil
	}
	var missing []byte
	_ = missing
	if int32(len(u.Username)) == 0 {
		missing = moxierun.Lit("$USER")
	}
	if int32(len(u.HomeDir)) == 0 {
		if int32(len(missing)) != 0 {
			missing = moxierun.Concat([]byte(missing), moxierun.Lit(", "))
		}
		missing = moxierun.Concat([]byte(missing), moxierun.Lit("$HOME"))
	}
	return u, fmt.Errorf(moxierun.Lit("user: Current requires cgo or %s set in environment"), missing)
}

func currentUID() (rs []byte) {
	if id := os.Getuid(); id >= 0 {
		return []byte(strconv.Itoa(id))
	}

	return moxierun.Lit("")
}

func currentGID() (rs []byte) {
	if id := os.Getgid(); id >= 0 {
		return []byte(strconv.Itoa(id))
	}
	return moxierun.Lit("")
}
