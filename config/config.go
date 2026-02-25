package config

type Config struct {
	Accounts []Account
}

type Account struct {
	Name string
	CDN  *JDCloudConfig
}

type JDCloudConfig struct {
	AK     string
	SK     string
	Region string
}
