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

func TestCommandsCgen(t *testing.T) {
	assert := assert.New(t)

	t.Run("cgen_success", func(t *testing.T) {
		configDir := "../testdata"
		configFile := filepath.Join(configDir, "cgen/success/main.ori")

		cmd := Cgen()
		ctx, cancel := context.WithCancel(context.Background())

		done := make(chan error, 1)
		go func() {
			done <- cmd.Run(ctx, []string{"cgen", "--file", configFile})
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

	t.Run("cgen_error_no_such_file_or_directory", func(t *testing.T) {
		configDir := "../testdata"
		configFile := filepath.Join(configDir, "main.ori")

		cmd := Cgen()
		assert.Error(cmd.Run(context.Background(), []string{"cgen", "--file", configFile}))
	})

	t.Run("cgen_error_no_file_or_directory", func(t *testing.T) {
		cmd := Cgen()
		assert.ErrorIs(walk.ErrNoFileOrDirectoryPassed, cmd.Run(context.Background(), []string{"cgen"}))
	})

	t.Run("cgen_error_no_such_file_or_directory", func(t *testing.T) {
		configDir := "../testdata/cgen/errors"
		configFile := filepath.Join(configDir, "main.ori")

		cmd := Cgen()
		assert.Error(cmd.Run(context.Background(), []string{"cgen", "--file", configFile}))
	})

	t.Run("cgen_test_data", func(t *testing.T) {
		workingDir, err := os.Getwd()
		assert.Nil(err)

		testdata := "../testdata/cgen"
		err = filepath.Walk(filepath.Join(workingDir, testdata),
			func(file string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if !info.IsDir() {
					cmd := Cgen()
					if strings.Contains(file, "success") {
						assert.NoError(cmd.Run(context.Background(), []string{"cgen", "--file", file}))
					} else {
						assert.Error(cmd.Run(context.Background(), []string{"cgen", "--file", file}))
					}
				}
				return nil
			})
		assert.Nil(err)
	})
}
