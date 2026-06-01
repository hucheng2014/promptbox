package cmd

import (
	"fmt"
	"strings"

	"github.com/jianglei/promptbox/store"
	"github.com/spf13/cobra"
)

var listTag string

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all prompt templates",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.New(store.DefaultPath())
		if err != nil {
			return err
		}

		prompts := s.List(listTag)
		if len(prompts) == 0 {
			if listTag != "" {
				fmt.Printf("No prompts found with tag %q\n", listTag)
			} else {
				fmt.Println("No prompts yet. Use 'promptbox add <name>' to create one.")
			}
			return nil
		}

		for _, p := range prompts {
			tags := ""
			if len(p.Tags) > 0 {
				tags = fmt.Sprintf(" [%s]", strings.Join(p.Tags, ", "))
			}
			preview := p.Content
			if len(preview) > 60 {
				preview = preview[:60] + "..."
			}
			preview = strings.ReplaceAll(preview, "\n", " ")
			fmt.Printf("  %-20s %s%s\n", p.Name, preview, tags)
		}
		return nil
	},
}

func init() {
	listCmd.Flags().StringVarP(&listTag, "tag", "t", "", "Filter by tag")
}
