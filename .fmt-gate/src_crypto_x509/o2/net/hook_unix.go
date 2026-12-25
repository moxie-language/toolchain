package net

import "moxieout/moxierun"

func hostsFilePath() (rs []byte) { return moxierun.Lit("/etc/hosts") }
