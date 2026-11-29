package platform

import (
	"os"
	"path/filepath"
)

const appDirName = "ezparking"

func DataDir() (string, error) {
	if v := os.Getenv("EZPARKING_DATA_DIR"); v != "" {
		return ensure(v)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return ensure(filepath.Join(base, appDirName))
}

func SubDir(name string) (string, error) {
	dir, err := DataDir()
	if err != nil {
		return "", err
	}
	return ensure(filepath.Join(dir, name))
}

func ensure(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}
