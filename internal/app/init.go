package app

import (
	"github.com/urfave/cli/v2"
)

func NewApp(app *cli.App) {
	*app = cli.App{
		Name:    "jdcloud-acme-hook",
		Version: "v1.0.0",
		Usage:   "jdcloud acme deploy hook",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "config",
				Aliases:  []string{"c"},
				Usage:    "Load configuration from `FILE`",
				Required: true,
			},
		},
		Before: beforeAction,
		After:  afterAction,
		Commands: []*cli.Command{
			{
				Name:     "certificate",
				Usage:    "certificate update in jdcloud",
				Category: "JDCloud",
				Action:   Deploy,
			},
		},
	}
}
