// I AM NOT DONE

// Once a week the session service died with "concurrent map writes". Its
// tests passed every time. session_racebug.go is the code that crashed and
// session.go is the fix. Before trusting the fix, write the test that
// catches the crash. A data race does not fail a test by itself, it only
// sometimes corrupts memory. The race detector (the chapter README names
// the flag) watches every memory access during the run and fails the test
// when two goroutines touch the same memory without synchronisation. It
// prints both stacks: the write and the earlier access it clashed with.
// It sees only what the test makes happen.
//
// Done when: (edit session_test.go) TestConcurrentTouch, using NewStore,
// fails on session_racebug.go under the race detector, passes on
// session.go, and returns only after every goroutine it started has finished.
// check_test.go runs it on both.
package racewitness
