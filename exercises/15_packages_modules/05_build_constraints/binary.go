// I AM NOT DONE

// Go cross-compiles from any machine: GOOS=windows GOARCH=amd64 go build
// builds a Windows binary on Linux. Code that differs per OS lives in
// separate files, and the go tool picks files by:
//
//   - a file name suffix that is a real GOOS or GOARCH, such as
//     x_windows.go, x_linux.go or x_arm64.go
//   - a build constraint line before the package clause:
//     //go:build linux || darwin    //go:build !windows    //go:build unix
//
// "unix" works in //go:build lines but is not a file name suffix, so
// x_unix.go with no constraint is compiled on every OS, Windows included.
//
// TODO:
//  1. Try it: GOOS=windows go build ./exercises/15_packages_modules/05_build_constraints
//  2. Fix suffix_unix.go so it is only compiled on Unix-like systems.
package buildconstraints

// BinaryName returns the file name `go build` gives a command on this OS.
func BinaryName(command string) string {
	return command + exeSuffix
}
