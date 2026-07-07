// Package platform provides operating system and distribution detection.
//
// This package abstracts away platform-specific logic so that the rest of
// the codebase can make decisions based on structured data rather than
// raw runtime.GOOS checks scattered everywhere.
//
// Design decision: We detect the distro by reading /etc/os-release on Linux.
// This is the standard mechanism defined by the freedesktop.org specification
// and is supported by all major distributions (Ubuntu, Fedora, Arch, Alpine, etc.).
package platform

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"strings"

	"github.com/devsnap-io/devsnap/pkg/types"
)

// Info holds all detected platform information.
// This is computed once at startup and passed through the application via
// dependency injection (not stored as a global).
type Info struct {
	types.PlatformInfo

	// HomeDir is the current user's home directory.
	HomeDir string

	// Username is the current user's login name.
	Username string

	// Hostname is the machine's hostname.
	Hostname string

	// ConfigDir is the XDG config directory (~/.config on Linux).
	ConfigDir string
}

// Detect gathers information about the current system.
//
// This function is intentionally not cached — it's called once at startup
// and the result is passed through the application. This avoids global state
// and makes testing easier (you can construct Info directly in tests).
func Detect() (*Info, error) {
	info := &Info{
		PlatformInfo: types.PlatformInfo{
			OS:   runtime.GOOS,
			Arch: runtime.GOARCH,
		},
	}

	// Resolve home directory
	currentUser, err := user.Current()
	if err != nil {
		return nil, fmt.Errorf("detecting current user: %w", err)
	}
	info.HomeDir = currentUser.HomeDir
	info.Username = currentUser.Username

	// Resolve hostname
	hostname, err := os.Hostname()
	if err != nil {
		return nil, fmt.Errorf("detecting hostname: %w", err)
	}
	info.Hostname = hostname

	// Resolve XDG config directory
	info.ConfigDir = resolveConfigDir(info.HomeDir)

	// Detect Linux distribution
	if runtime.GOOS == "linux" {
		info.Distro = detectLinuxDistro()
	}

	// Detect kernel version
	info.Kernel = detectKernel()

	return info, nil
}

// IsLinux returns true if the current OS is Linux.
func (i *Info) IsLinux() bool {
	return i.OS == "linux"
}

// IsDarwin returns true if the current OS is macOS.
func (i *Info) IsDarwin() bool {
	return i.OS == "darwin"
}

// IsWindows returns true if the current OS is Windows.
func (i *Info) IsWindows() bool {
	return i.OS == "windows"
}

// SupportsPlugin checks if the current platform is in the plugin's supported list.
func (i *Info) SupportsPlugin(platforms []string) bool {
	for _, p := range platforms {
		if p == i.OS {
			return true
		}
	}
	return false
}

// resolveConfigDir determines the XDG_CONFIG_HOME equivalent.
func resolveConfigDir(homeDir string) string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return xdg
	}
	switch runtime.GOOS {
	case "darwin":
		return homeDir + "/Library/Application Support"
	case "windows":
		if appData := os.Getenv("APPDATA"); appData != "" {
			return appData
		}
		return homeDir + "/AppData/Roaming"
	default:
		return homeDir + "/.config"
	}
}

// detectLinuxDistro reads /etc/os-release to determine the distribution.
// This is the freedesktop.org standard and is supported by all major distros.
func detectLinuxDistro() string {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var prettyName string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			prettyName = strings.TrimPrefix(line, "PRETTY_NAME=")
			prettyName = strings.Trim(prettyName, "\"")
			break
		}
	}
	return prettyName
}

// detectKernel returns the kernel version string.
func detectKernel() string {
	out, err := exec.Command("uname", "-r").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
