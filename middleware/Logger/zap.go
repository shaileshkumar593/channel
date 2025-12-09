package Logger

import (
	"go.uber.org/zap"
)

func InitializeLogger() (*zap.Logger, error) {
	logger, err := zap.NewProduction()
	return logger, err
}
