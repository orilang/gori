package commands

import (
	"context"

	"github.com/orilang/gori/backend/compiler"
	"github.com/orilang/gori/commons"
	"github.com/orilang/gori/walk"
	"github.com/urfave/cli/v3"
)

func Build() *cli.Command {
	var app commons.Config

	return &cli.Command{
		Name:  "build",
		Usage: "option to build C files from cgen outputs",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "file",
				Aliases:     []string{"f"},
				Usage:       "file to use",
				Destination: &app.File,
			},
			&cli.StringFlag{
				Name:        "directory",
				Aliases:     []string{"d"},
				Usage:       "directory to use",
				Destination: &app.Directory,
			},
		},
		Action: func(ctx context.Context, _ *cli.Command) error {
			if app.File == "" && app.Directory == "" {
				return walk.ErrNoFileOrDirectoryPassed
			}

			c, err := compiler.NewCompilerCLI(app)
			if err != nil {
				return err
			}

			return c.StartCompiler()
		},
	}
}
