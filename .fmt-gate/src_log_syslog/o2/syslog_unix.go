package syslog

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/net"
)

func unixSyslog() (conn serverConn, err error) {
	logTypes := [][]byte{moxierun.Lit("unixgram"), moxierun.Lit("unix")}
	_ = logTypes
	logPaths := [][]byte{moxierun.Lit("/dev/log"), moxierun.Lit("/var/run/syslog"), moxierun.Lit("/var/run/log")}
	_ = logPaths
	for _, network := range logTypes {
		_ = network
		for _, path := range logPaths {
			_ = path
			c, derr := net.Dial(network, path)
			_ = c
			_ = derr
			if derr == nil {
				return &netConn{conn: c, local: true}, nil
			}
		}
	}
	return nil, errors.New(moxierun.Lit("Unix syslog delivery error"))
}
