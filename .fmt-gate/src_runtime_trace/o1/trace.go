package trace

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
)

func Start(w io.Writer) (rerr error) { return errors.New(moxierun.Lit("not implemented")) }

func Stop() {
}

func NewTask(taskType []byte) (task *Task) { return nil }

type Task struct {
}

func (t Task) End() {
}

func Log(category []byte, message []byte) {
}

func Logf(category []byte, format []byte, args ...fmt.Stringer) {
}

func WithRegion(regionType []byte, fn func()) { fn() }

func StartRegion(regionType []byte) (r *Region) { return nil }

type Region struct {
}

func (r Region) End() {
}

func IsEnabled() (enabled bool) { return false }

//mxtogo:generated stringer
func (v Task) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Region) String() string {
	return string(moxierun.Render(v))
}
