package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/jianglei/promptbox/store"
	"github.com/spf13/cobra"
)

var addTags []string

var addCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Add a new prompt template",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Read content from stdin or interactively
		var content string
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			// Piped input
			scanner := bufio.NewScanner(os.Stdin)
			var lines []string
			for scanner.Scan() {
				lines = append(lines, scanner.Text())
			}
			content = strings.Join(lines, "\n")
		} else {
			// Interactive: read until empty line
			fmt.Println("Enter prompt content (end with an empty line):")
			scanner := bufio.NewScanner(os.Stdin)
			var lines []string
			for scanner.Scan() {
				line := scanner.Text()
				if line == "" {
					break
				}
				lines = append(lines, line)
			}
			content = strings.Join(lines, "\n")
		}

		if content == "" {
			return fmt.Errorf("content cannot be empty")
		}

		s, err := store.New(store.DefaultPath())
		if err != nil {
			return err
		}

		if err := s.Add(name, content, addTags); err != nil {
			return err
		}

		fmt.Printf("✓ Prompt %q saved", name)
		if len(addTags) > 0 {
			fmt.Printf(" [%s]", strings.Join(addTags, ", "))
		}
		fmt.Println()
		return nil
	},
}

func init() {
	addCmd.Flags().StringSliceVarP(&addTags, "tag", "t", nil, "Tags for the prompt (comma-separated or repeated)")
}
