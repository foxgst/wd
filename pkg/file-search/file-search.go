package filesearch

import (
	"fmt"

	"github.com/foxgst/wd/file-search/pkg/command"
	"github.com/spf13/cobra"
)

// NewFileSearchCommand creates and returns the file-search command
func NewFileSearchCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "file-search",
		Aliases: []string{"fs"},
		Short:   "Search for files with various filtering options",
		Long:    `Search for files with various filtering, sorting, and output options. This uses the file-search package functionality.`,
		Run:      command.RunSearch,
	}

	command.SetupFlags(cmd)

	// Add version subcommand
	cmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the version number",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("wd fs v1.0.0 (integrated with file-search v1.0.0)")
		},
	})

	return cmd
}
