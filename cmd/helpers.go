package cmd

import (
	"errors"
	"os"
)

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
