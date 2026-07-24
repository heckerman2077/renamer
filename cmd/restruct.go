/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"os"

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
	RunE: func(cmd *cobra.Command, args []string) error {
		// for debugging and testing
		// return nil

		if len(args) != 2 {
			return errors.New("restruct requires 2 arguments")
		}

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

		path := "."
		if renameAtDir != "" {
			if renameAtDir[len(renameAtDir)-1] == os.PathSeparator {
				// remove the path seperator character at the last rune if it is provided
				path = renameAtDir[:len(renameAtDir)-1]
			} else {
				path = renameAtDir
			}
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

func RestructInDir(path string, r restruct.Restruct) (renameCount int, e error) {
	prependPath := fmt.Sprintf("%s%s", path, string(os.PathSeparator))

	// to store the paths of subdirectories found
	// recurse into them right before returning if --recursive flag is given
	var subdirPaths []string

	files, err := os.ReadDir(path)
	if err != nil {
		return renameCount, err
	}

	for _, file := range files {
		if file.IsDir() {
			if recursive {
				// storing the paths of directories but not recursing right here
				// a QoL thing so you don't get a subdirectory rename in the middle of regular files
				// to avoid stuff like this:
				// file01.txt -> file01.md
				// subdir/otherfile.txt -> subdir/otherfile.md
				// file02.txt -> file02.md
				subdirPaths = append(subdirPaths, fmt.Sprintf("%s%s%s", path, string(os.PathSeparator), file.Name()))
			}
			continue
		}

		oldName := file.Name()
		newName, err := r.RestructString(oldName, nil)
		if _, ok := err.(restruct.REMatchingError); ok {
			// skip filesnames that do not fully match the regular expression
			continue
		}
		if err != nil {
			// fatal error
			return renameCount, err
		}
		oldPath := fmt.Sprintf("%s%s", prependPath, oldName)
		newPath := fmt.Sprintf("%s%s", prependPath, newName)

		// QoL: do not print the prepending './' if present
		oldPathPrint := oldPath
		newPathPrint := newPath
		if renameAtDir == "" {
			// renameAtDir being empty means operating in current working directory
			// './' is present so remove it when printing
			oldPathPrint = oldPath[2:]
			newPathPrint = newPath[2:]
		}

		// check if a file with newName already exists
		exists, isDir, err := fileExistsIsDir(newPath)
		if err != nil {
			// fatal error
			return renameCount, err
		}
		if exists {
			fmt.Printf("attempting rename: %s -> %s\n", oldPathPrint, newPathPrint)
			if isDir {
				// is directory, not overwritable
				fmt.Printf("but %s already exists and is a directory\n", newPathPrint)
				fmt.Println("skipping...")
				continue
			}

			// is regular file, overwritable
			fmt.Printf("but %s already exists\n", newPathPrint)
			// TODO prompt for overwrite

			fmt.Println("skipping...")
			continue
		}

		// to be renamed or actually renamed depending on the presence --confirm
		renameCount++

		// only print preview if confirm flag not present
		if !confirm {
			fmt.Printf("%s -> %s\n", oldPathPrint, newPathPrint)
			continue
		}

		// actual rename operation
		if err := os.Rename(oldPath, newPath); err != nil {
			return renameCount, err
		}
	}

	if recursive {
		// recurse into subdirectories and add its renameCount
		for _, subdirPath := range subdirPaths {
			subdirRenameCount, err := RestructInDir(subdirPath, r)
			renameCount += subdirRenameCount
			if err != nil {
				return renameCount, err
			}
		}
	}

	return renameCount, nil
}

func fileExistsIsDir(name string) (exists, isDir bool, e error) {
	info, err := os.Stat(name)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// does not exist
			return false, false, nil
		}
		// error other than os.ErrNotExist
		return false, false, err
	}

	if info.IsDir() {
		// exists and is a directory
		return true, true, nil
	}

	// exists but is a regular file (overwritable with os.Rename)
	return true, false, nil
}
