package logger

import (
	"EffectiveMobileSubscriptionTest/internal/domain"
	"go.uber.org/zap"
)

func InitLogger(cfg *domain.Config) (*zap.Logger, error) {

	switch cfg.Env {
	case "dev", "local":
		zapConfig := zap.NewDevelopmentConfig()
		zapConfig.Level = zap.NewAtomicLevelAt(cfg.LoggerLevel)
		return zapConfig.Build(zap.AddCaller())
	default: //prod
		zapConfig := zap.NewProductionConfig()
		zapConfig.Level = zap.NewAtomicLevelAt(cfg.LoggerLevel)
		return zapConfig.Build(zap.AddCaller())
	}

}
