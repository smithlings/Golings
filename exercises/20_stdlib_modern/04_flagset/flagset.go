// I AM NOT DONE

// The flag package parses command-line flags. The package-level functions
// (flag.Int, flag.Parse) use one global FlagSet that reads os.Args and
// exits the process on a bad flag. That works in a tiny main, but it gets
// in the way as soon as you want to test the parsing or add subcommands.
//
// A *flag.FlagSet from flag.NewFlagSet has the same methods as the package
// (Int, Bool, Parse, Args) but parses whatever slice you hand it. Its error
// handling mode decides between returning an error and calling os.Exit.
// There are flag types beyond numbers and strings, such as durations
// written as "30s".
//
// Ask yourself: What would happen to tests that use the global flag set?
//
// Done when: Parse can run many times; it fills Config with -port (default
// 8080), -timeout as a duration such as 1m (default 5s), -v, and the
// remaining arguments in Dirs; and returns an error for bad input.
package flagset

import (
	"flag"
	"time"
)

type Config struct {
	Port    int
	Timeout time.Duration
	Verbose bool
	Dirs    []string
}

// Parse reads flags from args (os.Args[1:] in a real main).
func Parse(args []string) (Config, error) {
	port := flag.Int("port", 8080, "port to listen on")
	timeout := flag.Int("timeout", 5, "request timeout in seconds")
	verbose := flag.Bool("v", false, "verbose logging")
	flag.Parse()
	return Config{
		Port:    *port,
		Timeout: time.Duration(*timeout) * time.Second,
		Verbose: *verbose,
	}, nil
}
