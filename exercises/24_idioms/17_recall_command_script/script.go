// I AM NOT DONE

// Run executes a script of commands, one per line: it skips blank lines,
// stops at the line "quit", and runs everything else. Operators report
// that commands written after "quit" still get executed, for example a
// deploy that was meant to be commented out by putting quit above it.
//
// Done when: Run returns the commands it executed, in order, skipping
// blank lines and ignoring "quit" and everything after it.
package script

// Run returns the commands that would be executed for lines.
func Run(lines []string) []string {
	var done []string
	for _, line := range lines {
		switch line {
		case "":
			continue
		case "quit":
			break
		}
		done = append(done, line)
	}
	return done
}
