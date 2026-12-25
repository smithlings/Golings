// This builds the program's slog logger from a level name given in a flag
// or an environment variable, such as "warn". Names are not case
// sensitive. An idea from an earlier chapter is wrong in this code.
//
// Done when: NewLogger returns a text logger writing to w that shows
// records at or above the named level, for the names debug, info, warn and
// error; and for any other name, including an empty one, returns an error
// that names it.
package loglevel

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

var levels = map[string]slog.Level{
	"debug": slog.LevelDebug,
	"info":  slog.LevelInfo,
	"warn":  slog.LevelWarn,
	"error": slog.LevelError,
}

func NewLogger(w io.Writer, name string) (*slog.Logger, error) {
	level, ok := levels[strings.ToLower(name)]
	if !ok {
		return nil, fmt.Errorf("unknown log level %q", name)
	}
	h := slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})
	return slog.New(h), nil
}
