package cmd

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/jianglei/promptbox/store"
	"github.com/spf13/cobra"
)

var getCopy bool

var getCmd = &cobra.Command{
	Use:   "get <name>",
	Short: "Get a prompt template (optionally copy to clipboard)",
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

		fmt.Println(p.Content)

		if getCopy {
			if err := copyToClipboard(p.Content); err != nil {
				fmt.Printf("(clipboard copy failed: %v)\n", err)
			} else {
				fmt.Println("\n✓ Copied to clipboard")
			}
		}

		return nil
	},
}

func copyToClipboard(text string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("pbcopy")
	case "linux":
		// Try xclip first, then xsel, then wl-copy
		if _, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.Command("xclip", "-selection", "clipboard")
		} else if _, err := exec.LookPath("xsel"); err == nil {
			cmd = exec.Command("xsel", "--clipboard", "--input")
		} else if _, err := exec.LookPath("wl-copy"); err == nil {
			cmd = exec.Command("wl-copy")
		} else {
			return fmt.Errorf("no clipboard tool found (install xclip, xsel, or wl-copy)")
		}
	default:
		return fmt.Errorf("clipboard not supported on %s", runtime.GOOS)
	}
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

func init() {
	getCmd.Flags().BoolVarP(&getCopy, "copy", "c", false, "Copy to clipboard")
}
