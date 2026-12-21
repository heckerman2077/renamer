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
	Short: "Restructure filenames in batch using regular expression",
	Long: `Usage: renamer restruct <REGEX> <TEMPLATE> [PATH]
	Use regular expression capture groups to capture parts of the original filename,
	access the captured groups with curly braces and group number, e.g. {1} is capture group 1

	Given files:
	01intro.pdf
	02basic.pdf
	......
	19last_topic.pdf
	20appendix.pdf

	The command below will print a preview of the renames will be printed.
	No files will be renamed unless the --confirm flag is given.
	I will only show part of the preview here for brevity.

	renamer restruct '(\d\d)(.*)(\.pdf)' 'some_title_ch{1}_{2}{3}'


	'01basic.pdf' -> 'some_title_ch01_intro.pdf'
	'02basic.pdf' -> 'some_title_ch02_basic.pdf'
	......
	'19last_topic.pdf' -> 'some_title_ch19_last_topic.pdf'
	'20appendix.pdf' -> 'some_title_ch20_appendix.pdf'
`,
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
