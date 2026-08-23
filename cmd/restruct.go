package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/heckerman2077/renamer/restruct"
)

func RestructInDir(path string, r restruct.Restruct) (renameCount int, e error) {
	// ensure path ends with os.PathSeperator
	if path[len(path)-1] != os.PathSeparator {
		path = fmt.Sprintf("%s%s", path, string(os.PathSeparator))
	}

	// to store the paths of subdirectories found
	// recurse into them right before returning if --recursive flag is given
	var subdirPaths []string

	files, err := os.ReadDir(path)
	if err != nil {
		return renameCount, err
	}

	for _, file := range files {
		if file.IsDir() {
			if Recursive {
				// storing the paths of directories but not recursing right here
				// a QoL thing so you don't get a subdirectory rename in the middle of regular files
				// to avoid stuff like this:
				// file01.txt -> file01.md
				// subdir/otherfile.txt -> subdir/otherfile.md
				// file02.txt -> file02.md
				subdirPaths = append(subdirPaths, fmt.Sprintf("%s%s", path, file.Name()))
			}
			continue
		}

		oldName := file.Name()
		oldPath := fmt.Sprintf("%s%s", path, oldName)

		var metadata map[string]string
		if MetadataEnabled {
			metadata, err = getMetadata(oldPath)
			if err != nil {
				return renameCount, fmt.Errorf("error obtaining metadata for %s: %w", oldPath, err)
			}
		}

		newName, err := r.RestructString(oldName, metadata)
		if _, ok := errors.AsType[restruct.REMatchingError](err); ok {
			// skip filesnames that do not fully match the regular expression
			continue
		}
		if e, ok := errors.AsType[restruct.ExpandValueNotFoundError](err); ok {
			if !MetadataEnabled {
				return renameCount, fmt.Errorf("%w, run renamer with --metadata flag to enable metadata", e)
			}

			fmt.Printf("Expand value for {%s} not found, skipping...\n", e.ExpandKey)
			continue
		}
		if err != nil {
			// fatal error
			return renameCount, err
		}
		newPath := fmt.Sprintf("%s%s", path, newName)

		// QoL: do not print the prepending './' if present
		// use oldPath, newPath when calling functions
		// use oldPathPrint, newPathPrint when printing to stdout
		oldPathPrint := oldPath
		newPathPrint := newPath
		if path[0] == '.' && path[1] == os.PathSeparator {
			// if './' is present, remove it when printing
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
		if !Confirm {
			fmt.Printf("%s -> %s\n", oldPathPrint, newPathPrint)
			continue
		}

		// actual rename operation
		if err := os.Rename(oldPath, newPath); err != nil {
			return renameCount, err
		}
	}

	if Recursive {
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
