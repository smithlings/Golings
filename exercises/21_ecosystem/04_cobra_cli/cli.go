// I AM NOT DONE

// github.com/spf13/cobra builds CLIs with subcommands: `kubectl get pods`,
// `gh pr create` and `hugo server` are built with cobra. Each command is a
// *cobra.Command. You attach children with AddCommand, and each flag belongs
// to one command.
//
//	version := &cobra.Command{
//		Use:  "version",
//		RunE: func(cmd *cobra.Command, args []string) error { ... },
//	}
//
// A command's Args field takes a validator that cobra runs before RunE;
// the package ships validators for common argument counts.
//
// Build commands in a constructor function instead of package variables,
// and write to the command's own output writer. A test can then build a
// fresh tree, call SetArgs and SetOut, and run Execute. For a single command with a few
// flags, the standard flag package is enough.
//
// Ask yourself: Who checks the argument count, cobra or your RunE?
//
// Done when: on the tree from NewRootCmd, `greet ada` writes "Hello, ada!"
// to the output set with SetOut, --shout writes it in capitals, and greet
// with no name returns an error.
package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "golings",
		Short:         "Practice Go one exercise at a time",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	var shout bool
	greet := &cobra.Command{
		Use:   "greet NAME",
		Short: "Say hello to a learner",
		RunE: func(cmd *cobra.Command, args []string) error {
			msg := fmt.Sprintf("Hello, %s!", args[0])
			if shout {
				msg = strings.ToUpper(msg)
			}
			fmt.Println(msg)
			return nil
		},
	}
	greet.Flags().BoolVar(&shout, "shout", false, "greet in capitals")

	return root
}
