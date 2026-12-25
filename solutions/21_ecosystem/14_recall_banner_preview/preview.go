// `preview --width N TEXT` prints the first N characters of TEXT and "..."
// when something was cut, for notification banners. It was written against
// English text. On a title with accented letters, or one in Japanese, the
// banner ends in a replacement character and downstream tools reject the
// output as invalid text.
//
// Done when:
//
//   - `--width N TEXT`, on the command from NewCmd, writes to the output set
//     with SetOut.
//   - TEXT of at most N characters is written as it is, with a newline.
//   - For a longer TEXT, the output is its first N characters followed by
//     "...".
//   - The output is always valid UTF-8.
//   - A width below 1 returns an error.
package preview

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

// NewCmd builds the preview command.
func NewCmd() *cobra.Command {
	var width int
	cmd := &cobra.Command{
		Use:           "preview TEXT",
		Args:          cobra.ExactArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if width < 1 {
				return errors.New("width must be at least 1")
			}
			fmt.Fprintln(cmd.OutOrStdout(), Truncate(args[0], width))
			return nil
		},
	}
	cmd.Flags().IntVar(&width, "width", 20, "characters to keep")
	return cmd
}

// Truncate returns the first n characters of s, with "..." when it cut.
func Truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
