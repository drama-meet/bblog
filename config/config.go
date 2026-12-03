package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	}
	Database struct {
		Dsn string `mapstructure:"dsn"`
	}
	Auth struct {
		JwtServer      string `mapstructure:"jwt_server"`
		TokenTotalHour int64  `mapstructure:"token_total_hour"`
	}
	LLM struct {
		Model   string `mapstructure:"model"`
		BaseURL string `mapstructure:"base_url"`
		URL     string `mapstructure:"url"`
		Timeout int    `mapstructure:"timeout"`
	}
}

func LoadConfig() (*Config, error) {
	v := viper.New()
	v.SetConfigFile("config/config.yaml")
	v.SetEnvPrefix("BLOG")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败：%w", err)
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败：%w", err)
	}
	return &cfg, nil
}
