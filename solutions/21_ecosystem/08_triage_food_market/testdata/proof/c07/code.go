package c07

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

func NewBot(orders io.Writer) func(message string) error {
	var urgent bool
	order := &cobra.Command{
		Use:  "order ARTICLE",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintf(orders, "%s, urgent: %t\n", args[0], urgent)
			return err
		},
	}
	order.Flags().BoolVar(&urgent, "urgent", false, "send it by taxi")
	bot := &cobra.Command{Use: "bot", SilenceUsage: true}
	bot.AddCommand(order)

	return func(message string) error {
		bot.SetArgs(strings.Fields(message))
		return bot.Execute()
	}
}
