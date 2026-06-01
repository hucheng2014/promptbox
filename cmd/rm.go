package cmd

import (
	"fmt"

	"github.com/jianglei/promptbox/store"
	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:   "rm <name>",
	Short: "Remove a prompt template",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.New(store.DefaultPath())
		if err != nil {
			return err
		}

		if err := s.Delete(args[0]); err != nil {
			return err
		}

		fmt.Printf("✓ Prompt %q removed\n", args[0])
		return nil
	},
}
