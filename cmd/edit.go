package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/jianglei/promptbox/store"
	"github.com/spf13/cobra"
)

var editTags []string

var editCmd = &cobra.Command{
	Use:   "edit <name>",
	Short: "Edit an existing prompt template in $EDITOR",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.New(store.DefaultPath())
		if err != nil {
			return err
		}

		p, err := s.Get(args[0])
		if err != nil {
			return err
		}

		// Write to temp file
		tmpFile, err := os.CreateTemp("", "promptbox-*.md")
		if err != nil {
			return err
		}
		defer os.Remove(tmpFile.Name())

		if _, err := tmpFile.WriteString(p.Content); err != nil {
			return err
		}
		tmpFile.Close()

		// Open in editor
		editor := os.Getenv("EDITOR")
		if editor == "" {
			editor = "vim"
		}
		editorCmd := exec.Command(editor, tmpFile.Name())
		editorCmd.Stdin = os.Stdin
		editorCmd.Stdout = os.Stdout
		editorCmd.Stderr = os.Stderr
		if err := editorCmd.Run(); err != nil {
			return fmt.Errorf("editor failed: %w", err)
		}

		// Read back
		newContent, err := os.ReadFile(tmpFile.Name())
		if err != nil {
			return err
		}

		content := strings.TrimRight(string(newContent), "\n")
		if content == p.Content && editTags == nil {
			fmt.Println("No changes.")
			return nil
		}

		if err := s.Update(args[0], content, editTags); err != nil {
			return err
		}

		fmt.Printf("✓ Prompt %q updated\n", args[0])
		return nil
	},
}

func init() {
	editCmd.Flags().StringSliceVarP(&editTags, "tag", "t", nil, "Update tags")
}
