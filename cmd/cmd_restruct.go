/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/heckerman2077/renamer/restruct"

	"github.com/spf13/cobra"
)

// restructCmd represents the restruct command
var restructCmd = &cobra.Command{
	Use:   "restruct",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		// for debugging and testing
		// return nil

		// create and initialize restruct type
		r, err := restruct.CreateRestruct(args[0], args[1])
		if err != nil {
			return err
		}

		if !confirm {
			fmt.Println()
			fmt.Println("--------------- Renamer Preview ---------------")
			fmt.Println("-------------- Command: restruct --------------")
			fmt.Printf("regular expression: '%s'\n", r.GetRE())
			fmt.Printf("template: '%s'\n", r.GetTemplate())
			fmt.Println()
		}

		path := "./"
		if renameAtDir != "" {
			path = renameAtDir
		}

		renameCount, err := RestructInDir(path, r)
		if err != nil {
			return err
		}

		fmt.Println()
		if !confirm {
			fmt.Printf("Files to be renamed: %d\n", renameCount)
			fmt.Println("--------------- End of Preview ---------------")
			fmt.Println("Run renamer again with the --confirm flag to apply the rename")
			fmt.Printf("Command: renamer restruct --confirm '%s' '%s'", r.GetRE(), r.GetTemplate())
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
}
