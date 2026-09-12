package cmd

import (
	"errors"
	"io/fs"
	"os"
)

func fileExistsIsDir(filepath string, fsys fs.FS) (exists, existsAndisDir bool, e error) {
	statFsys := fsys.(fs.StatFS)
	info, err := statFsys.Stat(filepath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// does not exist
			return false, false, nil
		}
		// error other than os.ErrNotExist
		return false, false, err
	}

	// file exists at this point

	if info.IsDir() {
		// exists and is a directory
		return true, true, nil
	}

	// exists but is a regular file (overwritable with os.Rename)
	return true, false, nil
}
