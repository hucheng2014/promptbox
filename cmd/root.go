package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "promptbox",
	Short: "A local prompt template manager for developers",
	Long:  `Promptbox helps you store, organize, and quickly retrieve LLM prompt templates from the command line.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(getCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(rmCmd)
	rootCmd.AddCommand(tagsCmd)
	rootCmd.AddCommand(editCmd)
}
