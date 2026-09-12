package cmd

import (
	"errors"
	"fmt"
)

type errObtainingMetadata struct {
	originalPath string
}

func (e errObtainingMetadata) Error() string {
	return fmt.Sprintf("error obtaining metadata for '%s'", e.originalPath)
}

type errMetadataNotEnabled struct {
	templateExpandStr string
}

func (e errMetadataNotEnabled) Error() string {
	return fmt.Sprintf("--metadata flag not provided, cannot find expand value for {%s}", e.templateExpandStr)
}

// the errors below this line are non-fatal

type errRenameAlreadyExists struct {
	originalPath     string
	alreadyExistPath string
	isDir            bool
}

func (e errRenameAlreadyExists) Error() string {
	if e.isDir {
		return fmt.Sprintf("skipping '%s' -> '%s', '%s' already exists and is a directory", e.originalPath, e.alreadyExistPath, e.alreadyExistPath)
	}
	return fmt.Sprintf("skipping '%s' -> '%s', '%s' already exists", e.originalPath, e.alreadyExistPath, e.alreadyExistPath)
}

type errMetadataNotFound struct {
	filepath          string
	templateExpandStr string
}

func (e errMetadataNotFound) Error() string {
	return fmt.Sprintf("skipping '%s' cannot find expand value for {%s}", e.filepath, e.templateExpandStr)
}

var errSkip = errors.New("skip")
