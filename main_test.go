package github

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"
)

func loadEnv(dir string) error {
	file := filepath.Join(dir, ".env")
	if _, err := os.Stat(file); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	return godotenv.Overload(file)
}

func TestMain(m *testing.M) {
	if err := loadEnv("."); err != nil {
		panic(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	if err := loadEnv(home); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
