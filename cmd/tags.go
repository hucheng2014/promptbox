package cmd

import (
	"fmt"

	"github.com/jianglei/promptbox/store"
	"github.com/spf13/cobra"
)

var tagsCmd = &cobra.Command{
	Use:   "tags",
	Short: "List all tags",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.New(store.DefaultPath())
		if err != nil {
			return err
		}

		tags := s.AllTags()
		if len(tags) == 0 {
			fmt.Println("No tags yet.")
			return nil
		}

		for _, t := range tags {
			fmt.Printf("  %s\n", t)
		}
		return nil
	},
}
