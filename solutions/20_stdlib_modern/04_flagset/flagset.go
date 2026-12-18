// The flag package parses command-line flags. The package-level functions
// (flag.Int, flag.Parse) use one global FlagSet that reads os.Args and
// exits the process on a bad flag. That works in a tiny main, but it gets
// in the way as soon as you want to test the parsing or add subcommands.
//
// The package can also make a flag set of your own, with the same methods
// as the package, which parses whatever slice you hand it. Its error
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
	"io"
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
	var cfg Config
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.IntVar(&cfg.Port, "port", 8080, "port to listen on")
	fs.DurationVar(&cfg.Timeout, "timeout", 5*time.Second, "request timeout")
	fs.BoolVar(&cfg.Verbose, "v", false, "verbose logging")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	cfg.Dirs = fs.Args()
	return cfg, nil
}
