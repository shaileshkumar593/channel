package utils

import (
	"go.uber.org/zap"
	"os"
	"syscall"
	"time"
)

// TriggerProcessRestart logs and then exits the process so K8s will restart the pod.
func TriggerProcessRestart(logger *zap.Logger) {
	// TriggerRestartSignal sends SIGTERM to our own process after a short delay.
	// This will be caught by main() signal handler and perform a graceful shutdown.
	logger.Warn("scheduling SIGTERM for process restart")
	time.Sleep(1 * time.Second)

	proc, err := os.FindProcess(os.Getpid())
	if err != nil {
		logger.Error("failed to find process", zap.Error(err))
		return
	}
	if err := proc.Signal(syscall.SIGTERM); err != nil {
		logger.Error("failed to send SIGTERM", zap.Error(err))
	}

}
