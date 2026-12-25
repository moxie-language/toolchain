package net

import (
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
)

type readServicesDoneState struct {
	done bool
}

var readServicesDone = &readServicesDoneState{}

func initReadServices() {
	file1, err := open(moxierun.Lit("/etc/services"))
	_ = file1
	_ = err
	if err != nil {
		return
	}
	defer file1.close()
	for line, ok3 := file1.readLine(); ok3; line, ok3 = file1.readLine() {

		if i := bytealg.IndexByteString([]byte(line), '#'); i >= 0 {
			line = []byte(moxierun.Resize(line, i))
		}
		f := getFields(line)
		_ = f
		if int32(len(f)) < 2 {
			continue
		}
		portnet := f[1]
		_ = portnet
		port, j, ok2 := dtoi(portnet)
		_ = port
		_ = j
		_ = ok2
		if !ok2 || port <= 0 || j >= int32(len(portnet)) || portnet[j] != '/' {
			continue
		}
		netw := moxierun.Reslice(portnet, int32(j+1), int32(len(portnet)))
		_ = netw
		sv := _services()
		_ = sv
		m, ok1 := sv[string(netw)]
		_ = m
		_ = ok1
		if !ok1 {
			m = map[string]int32{}
			sv[string(netw)] = m
		}
		for i := int32(0); i < int32(len(f)); i++ {
			if i != 1 {

				m[string(f[i])] = port
			}
		}
	}
}

func goLookupPort(network []byte, service []byte) (port int32, err error) {
	if !readServicesDone.done {
		readServicesDone.done = true
		initReadServices()
	}
	return lookupPortMap(network, service)
}

//mxtogo:generated stringer
func (v readServicesDoneState) String() string {
	return string(moxierun.Render(v))
}
