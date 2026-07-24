package cmd

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func getMetadata(path string) (map[string]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	metadata := map[string]string{}

	// metatdata provided by os.Stat (basically every file has these)
	metadata["size"] = fmt.Sprintf("%sB", strconv.FormatInt(info.Size(), 10))
	metadata["mod_time"] = info.ModTime().Format(time.TimeOnly)
	metadata["mod_date"] = info.ModTime().Format(time.DateOnly)

	// TODO parse metadata for specific file types

	return metadata, nil
}
