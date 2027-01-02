package cmd

import "runtime/debug"

// Build metadata is injected by goreleaser via -ldflags.
// Values retain these defaults for local development builds.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

const (
	unsetVersion  = "dev"
	unsetCommit   = "none"
	unsetDate     = "unknown"
	develVersion  = "(devel)"
	shortRevision = 12
)

// buildMetadata is the version, commit and build time that `loom version` reports.
type buildMetadata struct {
	version string
	commit  string
	date    string
}

// readBuildInfo is the seam over runtime/debug.ReadBuildInfo, so tests can supply build info.
var readBuildInfo = debug.ReadBuildInfo

// resolveBuildMetadata keeps every value goreleaser injected, and fills each unset one from the
// build info Go records in the binary. `go install ./cmd/loom` records the commit and its time;
// `go install github.com/orieken/loom/cmd/loom@v0.2.0` also records the module version.
func resolveBuildMetadata() buildMetadata {
	resolved := buildMetadata{version: version, commit: commit, date: date}
	info, isAvailable := readBuildInfo()
	if !isAvailable {
		return resolved
	}
	settings := vcsSettings(info)
	resolved.version = firstSet(resolved.version, unsetVersion, moduleVersion(info))
	resolved.commit = firstSet(resolved.commit, unsetCommit, revision(settings))
	resolved.date = firstSet(resolved.date, unsetDate, settings["vcs.time"])
	return resolved
}

func firstSet(injected, unset, fallback string) string {
	if injected != unset || fallback == "" {
		return injected
	}
	return fallback
}

func moduleVersion(info *debug.BuildInfo) string {
	if info.Main.Version == develVersion {
		return ""
	}
	return info.Main.Version
}

func vcsSettings(info *debug.BuildInfo) map[string]string {
	settings := make(map[string]string, len(info.Settings))
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}
	return settings
}

func revision(settings map[string]string) string {
	full := settings["vcs.revision"]
	if len(full) > shortRevision {
		full = full[:shortRevision]
	}
	if full != "" && settings["vcs.modified"] == "true" {
		return full + "-dirty"
	}
	return full
}
