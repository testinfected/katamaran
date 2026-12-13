package main

import (
	"runtime/debug"
	"testing"
)

func TestVersionIsReadFromBuildInfo(t *testing.T) {
	tests := []struct {
		name string
		info debug.BuildInfo
		want string
	}{
		{
			name: "of a tagged release",
			info: buildInfo("v0.1.0", "0123456789abcdef0123", "false"),
			want: "v0.1.0 (commit 0123456789ab)",
		},
		{
			name: "of a modified tree",
			info: buildInfo("v0.0.0-20261213040000-0123456789ab+dirty", "0123456789abcdef0123", "true"),
			want: "v0.0.0-20261213040000-0123456789ab+dirty (commit 0123456789ab, modified)",
		},
		{
			name: "without VCS information",
			info: debug.BuildInfo{Main: debug.Module{Version: "(devel)"}},
			want: "(devel)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := versionOf(&tt.info).String(); got != tt.want {
				t.Errorf("versionOf().String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func buildInfo(version, revision, modified string) debug.BuildInfo {
	return debug.BuildInfo{
		Main: debug.Module{Version: version},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: revision},
			{Key: "vcs.modified", Value: modified},
		},
	}
}
