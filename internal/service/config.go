package service

import (
	"github.com/bububa/jdcloud-acme-hook/config"
)

var configStore *config.Config

func Config() *config.Config {
	return configStore
}
