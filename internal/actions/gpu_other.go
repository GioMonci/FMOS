//go:build !windows

package actions

// GPUApps lists the graphics card makers' apps: none on this system yet.
// NVIDIA App, AMD Software, and Intel Driver & Support Assistant are made for
// Windows only.
func GPUApps() []GPUApp { return nil }
