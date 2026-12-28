package commands

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/orilang/gori/walk"
	"github.com/stretchr/testify/assert"
)

func TestCommandsBuild(t *testing.T) {
	assert := assert.New(t)

	t.Run("build_success", func(t *testing.T) {
		configDir := "../testdata"
		configFile := filepath.Join(configDir, "build/success/main.ori")

		cmd := Build()
		ctx, cancel := context.WithCancel(context.Background())

		done := make(chan error, 1)
		go func() {
			done <- cmd.Run(ctx, []string{"build", "--file", configFile})
		}()

		time.Sleep(time.Second)
		cancel()

		select {
		case err := <-done:
			assert.NoError(err)
		case <-time.After(time.Second):
			t.Fatal("timeout waiting for Run() to stop")
		}
	})

	t.Run("build_error_no_such_file_or_directory", func(t *testing.T) {
		configDir := "../testdata"
		configFile := filepath.Join(configDir, "main.ori")

		cmd := Build()
		assert.Error(cmd.Run(context.Background(), []string{"build", "--file", configFile}))
	})

	t.Run("build_error_no_file_or_directory", func(t *testing.T) {
		cmd := Build()
		assert.ErrorIs(walk.ErrNoFileOrDirectoryPassed, cmd.Run(context.Background(), []string{"build"}))
	})

	t.Run("build_error_no_such_file_or_directory", func(t *testing.T) {
		configDir := "../testdata/build/errors"
		configFile := filepath.Join(configDir, "main.ori")

		cmd := Build()
		assert.Error(cmd.Run(context.Background(), []string{"build", "--file", configFile}))
	})

	t.Run("build_test_data", func(t *testing.T) {
		workingDir, err := os.Getwd()
		assert.Nil(err)

		testdata := "../testdata/build"
		err = filepath.Walk(filepath.Join(workingDir, testdata),
			func(file string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if !info.IsDir() {
					cmd := Build()
					if strings.Contains(file, "success") {
						assert.NoError(cmd.Run(context.Background(), []string{"build", "--file", file}))
					} else {
						assert.Error(cmd.Run(context.Background(), []string{"build", "--file", file}))
					}
				}
				return nil
			})
		assert.Nil(err)
	})
}
