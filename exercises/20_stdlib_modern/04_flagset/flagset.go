// I AM NOT DONE

// The flag package parses command-line flags. The package-level functions
// (flag.Int, flag.Parse) use one global FlagSet that reads os.Args and
// exits the process on a bad flag. That works in a tiny main, but it gets
// in the way as soon as you want to test the parsing or add subcommands.
//
// Make your own FlagSet and parse a slice you were given:
//
//	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
//	fs.SetOutput(io.Discard)                  // or a writer you choose
//	fs.StringVar(&cfg.Dest, "dest", "/var/backups", "where to write")
//	fs.DurationVar(&cfg.Every, "every", time.Hour, "interval")
//	if err := fs.Parse(args); err != nil { return Config{}, err }
//	cfg.Paths = fs.Args()                     // what is left after the flags
//
// ContinueOnError makes Parse return an error instead of calling os.Exit.
// DurationVar parses "30s" for you.
//
// TODO:
//  1. Rewrite Parse to use its own FlagSet with ContinueOnError, so it can
//     run twice and reports bad input as an error.
//  2. Read -timeout as a time.Duration (default 5s), not as seconds.
//  3. Put the remaining arguments in Config.Dirs.
//
// Ask yourself: What would happen to tests that use the global flag set?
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
