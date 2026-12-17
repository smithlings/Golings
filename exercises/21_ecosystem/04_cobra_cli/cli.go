// I AM NOT DONE

// github.com/spf13/cobra builds CLIs with subcommands: `kubectl get pods`,
// `gh pr create` and `hugo server` are built with cobra. Each command is a
// *cobra.Command. You attach children with AddCommand, and each flag belongs
// to one command.
//
//	deploy := &cobra.Command{
//		Use:  "deploy ENV",
//		Args: cobra.ExactArgs(1), // cobra rejects the wrong count before RunE
//		RunE: func(cmd *cobra.Command, args []string) error {
//			fmt.Fprintf(cmd.OutOrStdout(), "deploying to %s\n", args[0])
//			return nil
//		},
//	}
//	deploy.Flags().BoolVar(&dryRun, "dry-run", false, "print the plan only")
//	root.AddCommand(deploy)
//
// Build commands in a constructor function instead of package variables,
// and write to cmd.OutOrStdout(). A test can then build a fresh tree, call
// SetArgs and SetOut, and run Execute. For a single command with a few
// flags, the standard flag package is enough.
//
// TODO:
//  1. Attach greet to the root command.
//  2. Make greet require exactly one argument, so a missing name is an
//     error instead of a panic.
//  3. Write the greeting to the command's output, not straight to stdout.
//
// Ask yourself: Who checks the argument count, cobra or your RunE?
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
