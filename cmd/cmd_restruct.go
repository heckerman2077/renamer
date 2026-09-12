/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"path/filepath"

	"github.com/spf13/cobra"
)

type restructFlags struct {
	confirm            bool
	recursive          bool
	metadataEnabled    bool
	includeDirectories bool
	overwrite          bool
}

var flagsGlobal restructFlags

// restructCmd represents the restruct command
var restructCmd = &cobra.Command{
	Use:   "restruct",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.

Usage: renamer restruct <REGEX> <TEMPLATE> [PATH]`,
	Args: cobra.RangeArgs(2, 3),
	RunE: func(cmd *cobra.Command, args []string) error {
		reString := args[0]
		template := args[1]
		path := "."
		// use the optional third argument [PATH] if provided
		if len(args) == 3 {
			path = filepath.Clean(args[2])
		}

		return handlerRestruct(flagsGlobal, path, reString, template)
	},
}

func init() {
	rootCmd.AddCommand(restructCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// restructCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// restructCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	rootCmd.PersistentFlags().BoolVarP(&flagsGlobal.confirm, "confirm", "c", false, "confirm rename operation")
	rootCmd.PersistentFlags().BoolVarP(&flagsGlobal.includeDirectories, "include-directories", "d", false, "include directories when renaming")
	rootCmd.PersistentFlags().BoolVarP(&flagsGlobal.metadataEnabled, "metadata", "m", false, "enable metadata to be used in rename template")
	rootCmd.PersistentFlags().BoolVarP(&flagsGlobal.recursive, "recursive", "r", false, "apply rename operation recursively")
	rootCmd.PersistentFlags().BoolVarP(&flagsGlobal.overwrite, "overwrite", "o", false, "overwrite existing non-directories if they share a to-be-renamed name")
}
