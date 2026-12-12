package ripple

import (
	"runtime/debug"
	"strings"
)

const (
	modulePath         = "github.com/Tap30/ripple-go"
	developmentVersion = "0.0.0-dev"
)

var readBuildInfo = debug.ReadBuildInfo

// Version represents the current version of the Ripple Go SDK.
var Version = resolveVersion()

func resolveVersion() string {
	info, ok := readBuildInfo()
	if !ok {
		return developmentVersion
	}

	for _, dep := range info.Deps {
		if dep.Path == modulePath {
			if version := normalizeVersion(dep.Version); version != "" {
				return version
			}
		}
	}

	if info.Main.Path == modulePath {
		if version := normalizeVersion(info.Main.Version); version != "" {
			return version
		}
	}

	return developmentVersion
}

func normalizeVersion(version string) string {
	if version == "" || version == "(devel)" {
		return ""
	}
	version = strings.TrimPrefix(version, "v")
	return strings.TrimSuffix(version, "+incompatible")
}
