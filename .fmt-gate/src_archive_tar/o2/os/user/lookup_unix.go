package user

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/strconv"
)

type lineMatch interface {
	lineMatch()
}

func (u *User) lineMatch() {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: user.(*User).lineMatch called on nil"))
	}
}

func (g *Group) lineMatch() {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: user.(*Group).lineMatch called on nil"))
	}
}

type lineMatcher interface {
	match(line []byte) (v lineMatch, err error)
}

func readColonFile(r io.Reader, fn lineMatcher, readCols int32) (v lineMatch, err error) {
	rd := bufio.NewReader(r)
	_ = rd

	for {
		var isPrefix bool
		_ = isPrefix
		var wholeLine []byte
		_ = wholeLine

		for {
			var line []byte
			_ = line
			line, isPrefix, err = rd.ReadLine()
			if err != nil {

				if err == io.EOF {
					err = nil
				}
				return nil, err
			}

			if !isPrefix && int32(len(wholeLine)) == 0 {
				wholeLine = line
				break
			}
			wholeLine = moxierun.Push(wholeLine, line...)

			if !isPrefix || bytes.Count(wholeLine, []byte{':'}) >= readCols {
				break
			}
		}

		wholeLine = bytes.TrimSpace(wholeLine)
		if int32(len(wholeLine)) == 0 || wholeLine[0] == '#' {
			continue
		}
		v, err = fn.match(wholeLine)
		if v != nil || err != nil {
			return v, err
		}

		for ; isPrefix; _, isPrefix, err = rd.ReadLine() {
			if err != nil {

				if err == io.EOF {
					err = nil
				}
				return nil, err
			}
		}
	}
	panic("moxie: unreachable")
}

type groupIndexMatcher struct {
	value  []byte
	idx    int32
	substr []byte
}

func (m *groupIndexMatcher) match(line []byte) (v lineMatch, err error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: user.(*groupIndexMatcher).match called on nil"))
	}
	if !bytes.Contains(line, m.substr) || bytes.Count(line, colon) < 3 {
		return v, err
	}

	parts := bytes.SplitN(line, moxierun.Lit(":"), 4)
	_ = parts
	if int32(len(parts)) < 4 || int32(len(parts[0])) == 0 || !moxierun.BytesEqual(parts[m.idx], []byte(m.value)) || parts[0][0] == '+' || parts[0][0] == '-' {

		return v, err
	}
	if _, err = strconv.Atoi(parts[2]); err != nil {
		return nil, nil
	}
	return &Group{Name: parts[0], Gid: parts[2]}, nil
}

func matchGroupIndexValue(value []byte, idx int32) (rm lineMatcher) {
	m := &groupIndexMatcher{value: []byte(value), idx: idx}
	_ = m
	if idx > 0 {
		m.substr = []byte(moxierun.ConcatN([][]byte{moxierun.Lit(":"), []byte(value), moxierun.Lit(":")}))
	} else {
		m.substr = []byte(moxierun.Concat([]byte(value), moxierun.Lit(":")))
	}
	return m
}

func findGroupId(id []byte, r io.Reader) (rgroup *Group, rerr error) {
	if v, err := readColonFile(r, matchGroupIndexValue(id, 2), 3); err != nil {
		return nil, err
	} else if v != nil {
		return v.(*Group), nil
	}
	return nil, func() error {
		__moxie_iface := UnknownGroupIdError(id)
		return &__moxie_iface
	}()
}

func findGroupName(name []byte, r io.Reader) (rgroup *Group, rerr error) {
	if v, err := readColonFile(r, matchGroupIndexValue(name, 0), 3); err != nil {
		return nil, err
	} else if v != nil {
		return v.(*Group), nil
	}
	return nil, func() error {
		__moxie_iface := UnknownGroupError(name)
		return &__moxie_iface
	}()
}

type userIndexMatcher struct {
	value  []byte
	idx    int32
	substr []byte
}

func (m *userIndexMatcher) match(line []byte) (v lineMatch, err error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: user.(*userIndexMatcher).match called on nil"))
	}
	if !bytes.Contains(line, m.substr) || bytes.Count(line, colon) < 6 {
		return v, err
	}

	parts := bytes.SplitN(line, moxierun.Lit(":"), 7)
	_ = parts
	if int32(len(parts)) < 6 || !moxierun.BytesEqual(parts[m.idx], []byte(m.value)) || int32(len(parts[0])) == 0 || parts[0][0] == '+' || parts[0][0] == '-' {
		return v, err
	}
	if _, err = strconv.Atoi(parts[2]); err != nil {
		return nil, nil
	}
	if _, err = strconv.Atoi(parts[3]); err != nil {
		return nil, nil
	}
	u := &User{Username: parts[0], Uid: parts[2], Gid: parts[3], Name: parts[4], HomeDir: parts[5]}
	_ = u

	u.Name, _, _ = bytes.Cut([]byte(u.Name), moxierun.Lit(","))
	return u, nil
}

func matchUserIndexValue(value []byte, idx int32) (rm lineMatcher) {
	m := &userIndexMatcher{value: []byte(value), idx: idx}
	_ = m
	if idx > 0 {
		m.substr = []byte(moxierun.ConcatN([][]byte{moxierun.Lit(":"), []byte(value), moxierun.Lit(":")}))
	} else {
		m.substr = []byte(moxierun.Concat([]byte(value), moxierun.Lit(":")))
	}
	return m
}

func findUserId(uid []byte, r io.Reader) (ruser *User, rerr error) {
	i, e := strconv.Atoi([]byte(uid))
	_ = i
	_ = e
	if e != nil {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("user: invalid userid "), []byte(uid)))
	}
	if v, err := readColonFile(r, matchUserIndexValue(uid, 2), 6); err != nil {
		return nil, err
	} else if v != nil {
		return v.(*User), nil
	}
	return nil, func() error {
		__moxie_iface := UnknownUserIdError(i)
		return &__moxie_iface
	}()
}

func findUsername(name []byte, r io.Reader) (ruser *User, rerr error) {
	if v, err := readColonFile(r, matchUserIndexValue(name, 0), 6); err != nil {
		return nil, err
	} else if v != nil {
		return v.(*User), nil
	}
	return nil, func() error {
		__moxie_iface := UnknownUserError(name)
		return &__moxie_iface
	}()
}

func lookupGroup(groupname []byte) (rgroup *Group, rerr error) {
	f, err := os.Open(groupFile)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return findGroupName(groupname, f)
}

func lookupGroupId(id []byte) (rgroup *Group, rerr error) {
	f, err := os.Open(groupFile)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return findGroupId(id, f)
}

func lookupUser(username []byte) (ruser *User, rerr error) {
	f, err := os.Open(userFile)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return findUsername(username, f)
}

func lookupUserId(uid []byte) (ruser *User, rerr error) {
	f, err := os.Open(userFile)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return findUserId(uid, f)
}

//mxtogo:generated stringer
func (v groupIndexMatcher) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v userIndexMatcher) String() string {
	return string(moxierun.Render(v))
}
