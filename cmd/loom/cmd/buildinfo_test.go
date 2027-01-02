package cmd

import (
	"runtime/debug"
	"testing"
)

func fakeBuildInfo(mainVersion string, settings map[string]string) func() (*debug.BuildInfo, bool) {
	return func() (*debug.BuildInfo, bool) {
		info := &debug.BuildInfo{Main: debug.Module{Version: mainVersion}}
		for key, value := range settings {
			info.Settings = append(info.Settings, debug.BuildSetting{Key: key, Value: value})
		}
		return info, true
	}
}

func withBuildMetadata(t *testing.T, injected buildMetadata, reader func() (*debug.BuildInfo, bool)) {
	t.Helper()
	savedVersion, savedCommit, savedDate, savedReader := version, commit, date, readBuildInfo
	version, commit, date, readBuildInfo = injected.version, injected.commit, injected.date, reader
	t.Cleanup(func() { version, commit, date, readBuildInfo = savedVersion, savedCommit, savedDate, savedReader })
}

var unsetBuild = buildMetadata{version: unsetVersion, commit: unsetCommit, date: unsetDate}

func TestResolveBuildMetadata(t *testing.T) {
	const fullRevision = "a2aaefe0123456789abcdef0123456789abcdef0"
	cases := []struct {
		name     string
		injected buildMetadata
		reader   func() (*debug.BuildInfo, bool)
		want     buildMetadata
	}{
		{
			name:     "go install ./cmd/loom in a clean checkout reports the commit and its time",
			injected: unsetBuild,
			reader:   fakeBuildInfo(develVersion, map[string]string{"vcs.revision": fullRevision, "vcs.time": "2026-12-31T20:00:00Z", "vcs.modified": "false"}),
			want:     buildMetadata{version: unsetVersion, commit: "a2aaefe01234", date: "2026-12-31T20:00:00Z"},
		},
		{
			name:     "a checkout with uncommitted changes marks the commit dirty",
			injected: unsetBuild,
			reader:   fakeBuildInfo(develVersion, map[string]string{"vcs.revision": fullRevision, "vcs.modified": "true"}),
			want:     buildMetadata{version: unsetVersion, commit: "a2aaefe01234-dirty", date: unsetDate},
		},
		{
			name:     "go install of a tagged module reports the module version",
			injected: unsetBuild,
			reader:   fakeBuildInfo("v0.2.0", nil),
			want:     buildMetadata{version: "v0.2.0", commit: unsetCommit, date: unsetDate},
		},
		{
			name:     "goreleaser values win over build info",
			injected: buildMetadata{version: "v0.2.0", commit: "abc1234", date: "2027-01-02"},
			reader:   fakeBuildInfo("v9.9.9", map[string]string{"vcs.revision": fullRevision, "vcs.time": "2020-01-01T00:00:00Z"}),
			want:     buildMetadata{version: "v0.2.0", commit: "abc1234", date: "2027-01-02"},
		},
		{
			name:     "no build info keeps the defaults",
			injected: unsetBuild,
			reader:   func() (*debug.BuildInfo, bool) { return nil, false },
			want:     unsetBuild,
		},
		{
			name:     "a short revision is kept whole",
			injected: unsetBuild,
			reader:   fakeBuildInfo("", map[string]string{"vcs.revision": "abc123"}),
			want:     buildMetadata{version: unsetVersion, commit: "abc123", date: unsetDate},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			withBuildMetadata(t, testCase.injected, testCase.reader)
			if got := resolveBuildMetadata(); got != testCase.want {
				t.Fatalf("resolveBuildMetadata() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
