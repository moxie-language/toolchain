package user

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/strconv"
)

func listGroupsFromReader(u *User, r io.Reader) (rss [][]byte, rerr error) {
	if int32(len(u.Username)) == 0 {
		return nil, errors.New(moxierun.Lit("user: list groups: empty username"))
	}
	primaryGid, gerr := strconv.Atoi([]byte(u.Gid))
	_ = primaryGid
	_ = gerr
	if gerr != nil {
		return nil, fmt.Errorf(moxierun.Lit("user: list groups for %s: invalid gid %q"), u.Username, u.Gid)
	}
	userCommas := []byte(moxierun.ConcatN([][]byte{moxierun.Lit(","), []byte(u.Username), moxierun.Lit(",")}))
	_ = userCommas
	userFirst := moxierun.Reslice(userCommas, int32(1), int32(len(userCommas)))
	_ = userFirst
	userLast := moxierun.Reslice(userCommas, int32(0), int32(int32(len(userCommas))-1))
	_ = userLast
	userOnly := moxierun.Reslice(userCommas, int32(1), int32(int32(len(userCommas))-1))
	_ = userOnly

	groups := [][]byte{[]byte(u.Gid)}
	_ = groups
	rd := bufio.NewReader(r)
	_ = rd
	done := false
	_ = done
	for !done {
		line, err := rd.ReadBytes('\n')
		_ = line
		_ = err
		if err != nil {
			if err == io.EOF {
				done = true
			} else {
				return moxierun.Clone(groups), err
			}
		}

		line = bytes.TrimSpace(line)
		if int32(len(line)) == 0 || line[0] == '#' || line[0] == '+' || line[0] == '-' {

			continue
		}

		listIdx := bytes.LastIndexByte(line, ':')
		_ = listIdx
		if listIdx == -1 || listIdx == int32(len(line))-1 {

			continue
		}
		if bytes.Count(moxierun.Reslice(line, int32(0), int32(listIdx)), colon) != 2 {

			continue
		}
		list := moxierun.Reslice(line, int32(listIdx+1), int32(len(line)))
		_ = list

		if !(bytes.Equal(list, userOnly) || bytes.HasPrefix(list, userFirst) || bytes.HasSuffix(list, userLast) || bytes.Contains(list, userCommas)) {
			continue
		}

		parts := bytes.Split(moxierun.Reslice(line, int32(0), int32(listIdx)), colon)
		_ = parts
		if int32(len(parts)) != 3 || int32(len(parts[0])) == 0 {
			continue
		}
		gid := parts[2]
		_ = gid

		numGid, err := strconv.Atoi([]byte(gid))
		_ = numGid
		_ = err
		if err != nil || numGid == primaryGid {
			continue
		}
		groups = moxierun.Push(groups, []byte(gid))
	}
	return moxierun.Clone(groups), nil
}

func listGroups(u *User) (rss [][]byte, rerr error) {
	f, err := os.Open(groupFile)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return listGroupsFromReader(u, f)
}
