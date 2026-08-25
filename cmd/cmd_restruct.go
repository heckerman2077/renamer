/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/heckerman2077/renamer/restruct"

	"github.com/spf13/cobra"
)

type restructFlags struct {
	confirm            bool
	recursive          bool
	metadataEnabled    bool
	includeDirectories bool
}

var flags restructFlags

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
		// for debugging and testing
		// return nil

		// create and initialize restruct type
		r, err := restruct.CreateRestruct(args[0], args[1])
		if err != nil {
			return err
		}

		if !flags.confirm {
			fmt.Println()
			fmt.Println("--------------- Renamer Preview ---------------")
			fmt.Println("-------------- Command: restruct --------------")
			fmt.Printf("regular expression: '%s'\n", r.GetRE())
			fmt.Printf("template: '%s'\n", r.GetTemplate())
			fmt.Println()
		}

		path := "."
		// use the optional third argument [PATH] if provided
		if len(args) == 3 {
			path = filepath.Clean(args[2])
		}

		fsys := os.DirFS(path)
		readDirFsys, ok := fsys.(fs.ReadDirFS)
		if !ok {
			return errors.New("os.DirFS did not return a result implementing fs.ReadDirFS")
		}
		renameCount, err := RestructInDir(flags, readDirFsys, path, r)
		if err != nil {
			return err
		}

		fmt.Println()
		if !flags.confirm {
			fmt.Printf("Files to be renamed: %d\n", renameCount)
			fmt.Println("--------------- End of Preview ---------------")
			fmt.Println("Run renamer again with the --confirm flag to apply the rename")
		} else {
			fmt.Printf("Files renamed: %d\n", renameCount)
		}

		return nil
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
	rootCmd.PersistentFlags().BoolVarP(&flags.confirm, "confirm", "c", false, "confirm rename operation")
	rootCmd.PersistentFlags().BoolVarP(&flags.includeDirectories, "include-directories", "d", false, "include directories when renaming")
	rootCmd.PersistentFlags().BoolVarP(&flags.metadataEnabled, "metadata", "m", false, "enable metadata to be used in rename template")
	rootCmd.PersistentFlags().BoolVarP(&flags.recursive, "recursive", "r", false, "apply rename operation recursively")
}
