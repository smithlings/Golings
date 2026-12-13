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
