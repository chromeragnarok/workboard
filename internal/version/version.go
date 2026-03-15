package version

import (
	"runtime/debug"
	"strings"
)

const shortRevisionLength = 12

// Build can be injected at build time with Go linker flags.
var Build = ""

type BuildSetting struct {
	Key   string
	Value string
}

func Current() string {
	return Resolve(Build, readBuildSettings())
}

func Resolve(build string, settings []BuildSetting) string {
	if release := strings.TrimSpace(build); release != "" {
		return "workboard " + release
	}

	if revision := revisionFrom(settings); revision != "" {
		return "workboard " + shortRevision(revision)
	}

	return "workboard dev"
}

func readBuildSettings() []BuildSetting {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil
	}

	settings := make([]BuildSetting, 0, len(info.Settings))
	for _, setting := range info.Settings {
		settings = append(settings, BuildSetting{
			Key:   setting.Key,
			Value: setting.Value,
		})
	}
	return settings
}

func revisionFrom(settings []BuildSetting) string {
	for _, setting := range settings {
		if setting.Key == "vcs.revision" {
			return strings.TrimSpace(setting.Value)
		}
	}
	return ""
}

func shortRevision(revision string) string {
	if len(revision) <= shortRevisionLength {
		return revision
	}
	return revision[:shortRevisionLength]
}
