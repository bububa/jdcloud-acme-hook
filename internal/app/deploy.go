package app

import (
	"context"
	"log/slog"

	"github.com/urfave/cli/v2"

	"github.com/bububa/jdcloud-acme-hook/config"
	"github.com/bububa/jdcloud-acme-hook/internal/cdn"
	"github.com/bububa/jdcloud-acme-hook/internal/model"
	"github.com/bububa/jdcloud-acme-hook/internal/service"
)

func Deploy(c *cli.Context) error {
	ctx := c.Context
	var lastErr error
	for _, cfg := range service.Config().Accounts {
		if err := AccountDeploy(ctx, &cfg); err != nil {
			slog.ErrorContext(ctx, "account deployment failed", "account", cfg.Name, "error", err)
			lastErr = err
		}
	}
	return lastErr
}

func AccountDeploy(ctx context.Context, cfg *config.Account) error {
	slog.InfoContext(ctx, "DEPLOYING", "account", cfg.Name)
	cert := new(model.Cert)
	if err := cert.LoadFromEnv(); err != nil {
		slog.ErrorContext(ctx, "load certification info from env failed", "error", err)
		return err
	}
	if cfg.CDN != nil {
		if err := cdn.Certificate(ctx, cfg.CDN, cert); err != nil {
			slog.ErrorContext(ctx, "update CDN certificate failed", "account", cfg.Name, "error", err)
			return err
		}
		slog.InfoContext(ctx, "updated CDN certification", "account", cfg.Name)
	}
	slog.InfoContext(ctx, "DEPLOYED", "account", cfg.Name)
	return nil
}
