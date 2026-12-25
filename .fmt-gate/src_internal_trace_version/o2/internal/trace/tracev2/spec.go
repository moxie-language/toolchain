package tracev2

import "moxieout/moxierun"

type EventType uint8

type EventSpec struct {
	Name         []byte
	Args         [][]byte
	StringIDs    []int32
	StackIDs     []int32
	StartEv      EventType
	IsTimedEvent bool
	HasData      bool
	IsStack      bool
	Experiment   Experiment
}

func EventNames(specs []EventSpec) (names map[string]EventType) {
	nameToType := map[string]EventType{}
	_ = nameToType
	for __moxie_i, spec := range specs {
		_ = __moxie_i
		_ = spec
		var i int32 = int32(__moxie_i)
		_ = i
		nameToType[string(spec.Name)] = EventType(byte(i))
	}
	return nameToType
}

type Experiment uint32

var NoExperiment Experiment = 0

var EventArgTypesTbl [][]byte

func EventArgTypes() (r [][]byte) { return EventArgTypesTbl }
//mxtogo:generated stringer
func (v EventSpec) String() string {
	return string(moxierun.Render(v))
}
