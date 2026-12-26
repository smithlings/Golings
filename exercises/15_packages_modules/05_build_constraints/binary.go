// I AM NOT DONE

// Go cross-compiles from any machine: GOOS=windows GOARCH=amd64 go build
// builds a Windows binary on Linux. GOOS names the operating system that the
// binary is for, and GOARCH the kind of processor. Code that differs per OS
// lives in separate files, and the go tool picks files by:
//
//   - a file name suffix that is a real GOOS or GOARCH, such as
//     x_windows.go, x_linux.go or x_arm64.go
//   - a build constraint line before the package clause:
//     //go:build linux || darwin    //go:build !windows    //go:build unix
//
// Try: GOOS=windows go build ./exercises/15_packages_modules/05_build_constraints
//
// Done when: BinaryName returns the right file name on your OS, and
// GOOS=linux, darwin, freebsd and windows builds of this package all
// succeed.
package buildconstraints

// BinaryName returns the file name `go build` gives a command on this OS.
func BinaryName(command string) string {
	return command + exeSuffix
}
