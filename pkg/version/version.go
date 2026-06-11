// Package version exposes the current version of sulpher.
package version

import (
	_ "embed"
	"strings"
)

//go:embed version.txt
var versionFile string

// Version is the current sulpher version string (e.g. "0.2.0").
var Version = strings.TrimSpace(versionFile)

// Full returns a human-readable version string.
func Full() string {
	return "sulpher version " + Version
}
