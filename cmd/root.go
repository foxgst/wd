package cmd

import (
	filesearch "github.com/foxgst/wd/pkg/file-search"
	"github.com/spf13/cobra"
)

var (
	rootCmd = &cobra.Command{
		Use:   "wd",
		Short: "A comprehensive command line tool for various file system operations",
		Long:  `wd is a CLI tool that provides various file system operations including powerful file search capabilities.`,
	}
)

// Execute executes the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Add file-search command with fs alias
	rootCmd.AddCommand(filesearch.NewFileSearchCommand())
}
