package config

import (
	"EffectiveMobileSubscriptionTest/internal/domain"
	"github.com/spf13/viper"
)

func LoadConfigs(configName, configPath string) (*domain.Config, error) {
	viper.SetConfigName(configName)
	viper.AddConfigPath(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg domain.Config

	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
