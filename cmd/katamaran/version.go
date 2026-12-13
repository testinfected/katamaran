package main

import (
	"fmt"
	"runtime/debug"
)

// version identifies a build of Katamaran, from the information the Go
// toolchain records in the binary.
type version struct {
	// Version is the module version: a tag, or a pseudo-version between tags.
	Version string
	// Commit is the VCS revision the binary was built from, if known.
	Commit string
	// Modified tells whether the working tree had uncommitted changes.
	Modified bool
}

func currentVersion() version {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return version{Version: "unknown"}
	}
	return versionOf(info)
}

func versionOf(info *debug.BuildInfo) version {
	v := version{Version: info.Main.Version}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			v.Commit = setting.Value
		case "vcs.modified":
			v.Modified = setting.Value == "true"
		}
	}
	return v
}

func (v version) String() string {
	s := v.Version
	if v.Commit == "" {
		return s
	}
	s += fmt.Sprintf(" (commit %.12s", v.Commit)
	if v.Modified {
		s += ", modified"
	}
	return s + ")"
}
