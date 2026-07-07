// Package buildinfo holds build-time metadata injected via ldflags.
//
// Values are set during compilation by the Makefile:
//
//	go build -ldflags "-X .../buildinfo.Version=$(VERSION) ..."
package buildinfo

// These variables are populated at build time via -ldflags.
// See Makefile for the injection mechanism.
var (
	// Version is the semantic version or git describe output.
	Version = "dev"

	// Commit is the short git commit hash.
	Commit = "unknown"

	// BuildTime is the UTC timestamp of the build.
	BuildTime = "unknown"
)
