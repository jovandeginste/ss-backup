package smartschool

import (
	"encoding/json"
	"os"
)

func fileExists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

func writeJSON(filename string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0o644) //nolint:gosec
}
