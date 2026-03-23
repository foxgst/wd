package main

import (
	"fmt"
	"os"

	"github.com/foxgst/wd/file-search/pkg/command"
	"github.com/spf13/cobra"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "file-search",
		Short: "A Windows file search tool",
		Long:  `A comprehensive file search tool for Windows with various filtering, sorting, and output options.`,
		Run:   command.RunSearch,
	}

	command.SetupFlags(rootCmd)

	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the version number",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("file-search v1.0.0")
		},
	})

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
