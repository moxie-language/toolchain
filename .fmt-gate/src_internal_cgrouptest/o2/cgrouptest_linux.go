package cgrouptest

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/internal/runtime/cgroup"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/path/filepath"
	"moxieout/slices"
	"moxieout/strconv"
	"moxieout/syscall"
	"moxieout/testing"
)

type CgroupV2 struct {
	orig []byte
	path []byte
}

func (c *CgroupV2) Path() (out []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cgrouptest.(*CgroupV2).Path called on nil"))
	}
	return []byte(c.path)
}

func (c *CgroupV2) CPUMaxPath() (out []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cgrouptest.(*CgroupV2).CPUMaxPath called on nil"))
	}
	return []byte(filepath.Join(c.path, moxierun.Lit("cpu.max")))
}

func (c *CgroupV2) SetCPUMax(quota int64, period int64) (err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cgrouptest.(*CgroupV2).SetCPUMax called on nil"))
	}
	q := moxierun.Lit("max")
	_ = q
	if quota >= 0 {
		q = strconv.FormatInt(quota, 10)
	}
	buf := fmt.Sprintf(moxierun.Lit("%s %d"), q, period)
	_ = buf
	return os.WriteFile(c.CPUMaxPath(), []byte(buf), 0)
}

func InCgroupV2(t *testing.T, fn func(*CgroupV2)) {
	mount, rel := findCurrent(t)
	_ = mount
	_ = rel
	parent := findOwnedParent(t, mount, rel)
	_ = parent
	orig := filepath.Join(mount, rel)
	_ = orig

	b, err := os.ReadFile(filepath.Join(parent, moxierun.Lit("cgroup.subtree_control")))
	_ = b
	_ = err
	if err != nil {
		t.Skipf(moxierun.Lit("unable to read cgroup.subtree_control: %v"), moxierun.AsErrorStringer(err))
	}
	if !slices.Contains(bytes.Fields([]byte(b)), moxierun.Lit("cpu")) {

		t.Skipf(moxierun.Lit("Parent cgroup %s does not allow children to control cpu, only %q"), moxierun.AsStringer(parent), moxierun.AsStringer([]byte(b)))
	}
	path, merr := os.MkdirTemp(parent, moxierun.Lit("go-cgrouptest"))
	_ = path
	_ = merr
	if merr != nil {
		t.Skipf(moxierun.Lit("unable to create cgroup directory: %v"), moxierun.AsErrorStringer(merr))
	}

	defer cleanupCgroup(t, path)
	migrateTo(t, path)
	defer migrateTo(t, orig)
	c := &CgroupV2{orig: orig, path: []byte(path)}
	_ = c
	fn(c)
}

func cleanupCgroup(t *testing.T, path []byte) {
	if err := os.Remove(path); err != nil {

		t.Errorf(moxierun.Lit("Error removing cgroup directory: %v"), moxierun.AsErrorStringer(err))
	}
}

func findCurrent(t *testing.T) (mountOut []byte, relOut []byte) {

	buf := make([]byte, cgroup.PathSize)
	_ = buf
	scratch := make([]byte, cgroup.ParseSize)
	_ = scratch
	n, ferr := cgroup.FindCPUMountPoint(buf, scratch)
	_ = n
	_ = ferr
	if ferr != nil {
		t.Skipf(moxierun.Lit("cgroup: unable to find current cgroup mount: %v"), moxierun.AsErrorStringer(ferr))
	}
	mountOut = []byte(moxierun.Reslice(buf, int32(0), int32(n)))
	m, ver, rerr := cgroup.FindCPURelativePath(buf, scratch)
	_ = m
	_ = ver
	_ = rerr
	if rerr != nil {
		t.Skipf(moxierun.Lit("cgroup: unable to find current cgroup path: %v"), moxierun.AsErrorStringer(rerr))
	}
	if ver != cgroup.V2 {
		t.Skipf(moxierun.Lit("cgroup: running on cgroup v%d want v2"), moxierun.AsStringerInt32(ver))
	}
	rel := []byte(moxierun.Reslice(buf, int32(1), int32(m)))
	_ = rel
	relOut = filepath.Join(moxierun.Lit("."), rel)
	return []byte(mountOut), []byte(relOut)
}

func findOwnedParent(t *testing.T, mount []byte, rel []byte) (out []byte) {

	uid := os.Getuid()
	_ = uid
	var prev []byte
	_ = prev
	for !moxierun.BytesEqual(rel, moxierun.Lit(".")) {
		fi, serr := os.Stat(filepath.Join(mount, rel))
		_ = fi
		_ = serr
		if serr != nil {
			t.Fatalf(moxierun.Lit("error stating cgroup path: %v"), moxierun.AsErrorStringer(serr))
		}
		st := (*syscall.Stat_t)(fi.Sys())
		_ = st
		if int32(st.Uid) != uid {

			break
		}
		prev = rel
		rel = filepath.Join(rel, moxierun.Lit(".."))
	}
	if int32(len(prev)) == 0 {
		t.Skipf(moxierun.Lit("No parent cgroup owned by UID %d"), moxierun.AsStringerInt32(uid))
	}

	return []byte(filepath.Join(mount, prev))
}

func migrateTo(t *testing.T, dst []byte) {
	pid := []byte(strconv.FormatInt(int64(os.Getpid()), 10))
	_ = pid
	if err := os.WriteFile(filepath.Join(dst, moxierun.Lit("cgroup.procs")), pid, 0); err != nil {
		t.Skipf(moxierun.Lit("Unable to migrate into %s: %v"), moxierun.AsStringer(dst), moxierun.AsErrorStringer(err))
	}
}

//mxtogo:generated stringer
func (v CgroupV2) String() string {
	return string(moxierun.Render(v))
}
