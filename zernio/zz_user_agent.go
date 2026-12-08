package zernio

import (
	"runtime/debug"
	"strings"
)

// Hand-written (zz_ prefix): openapi-generator never writes this file, so it
// survives regeneration. The Regenerate workflow points the generated
// NewConfiguration default at userAgent().

const modulePath = "github.com/zernio-dev/zernio-go"

func userAgent() string {
	return "zernio-go/" + sdkVersion()
}

func sdkVersion() string {
	info, available := debug.ReadBuildInfo()
	if !available {
		return "dev"
	}
	return moduleVersion(info)
}

// moduleVersion is the zernio-go version in the binary: the dependency
// version (e.g. "0.2.34") when an app imports the SDK, or "dev" otherwise.
func moduleVersion(info *debug.BuildInfo) string {
	if info.Main.Path == modulePath {
		return versionOrDev(info.Main.Version)
	}
	for _, dependency := range info.Deps {
		if dependency.Path == modulePath {
			return versionOrDev(dependency.Version)
		}
	}
	return "dev"
}

func versionOrDev(version string) string {
	if version == "" || version == "(devel)" {
		return "dev"
	}
	return strings.TrimPrefix(version, "v")
}
