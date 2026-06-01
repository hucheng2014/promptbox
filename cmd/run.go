package cmd

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/jianglei/promptbox/store"
	"github.com/spf13/cobra"
)

var runVars []string

var runCmd = &cobra.Command{
	Use:   "run <name>",
	Short: "Render a prompt template with variable substitution",
	Long:  `Variables in templates use {{var_name}} syntax. Pass values with --var key=value.`,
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

		// Parse variables
		vars := make(map[string]string)
		for _, v := range runVars {
			parts := strings.SplitN(v, "=", 2)
			if len(parts) != 2 {
				return fmt.Errorf("invalid variable format %q (use key=value)", v)
			}
			vars[parts[0]] = parts[1]
		}

		// Replace {{var}} patterns
		re := regexp.MustCompile(`\{\{\s*(\w+)\s*\}\}`)
		result := re.ReplaceAllStringFunc(p.Content, func(match string) string {
			key := strings.TrimSpace(match[2 : len(match)-2])
			if val, ok := vars[key]; ok {
				return val
			}
			return match // leave unreplaced
		})

		// Warn about unreplaced variables
		remaining := re.FindAllString(result, -1)
		if len(remaining) > 0 {
			fmt.Fprintf(cmd.ErrOrStderr(), "⚠ Unreplaced variables: %s\n", strings.Join(remaining, ", "))
		}

		fmt.Println(result)

		if getCopy {
			if err := copyToClipboard(result); err == nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "✓ Copied to clipboard")
			}
		}

		return nil
	},
}

func init() {
	runCmd.Flags().StringSliceVar(&runVars, "var", nil, "Variable substitution (key=value, repeatable)")
	runCmd.Flags().BoolVarP(&getCopy, "copy", "c", false, "Copy result to clipboard")
}
