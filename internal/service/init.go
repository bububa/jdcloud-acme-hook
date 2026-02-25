package service

import (
	"context"

	"github.com/bububa/jdcloud-acme-hook/config"
)

func Init(ctx context.Context, cfg *config.Config) {
	configStore = cfg
}
