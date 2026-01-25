package helpers

import "go.uber.org/zap"

type AppLogger struct {
	log *zap.Logger
}

func NewLogger(log *zap.Logger) *AppLogger {
	return &AppLogger{log: log}
}

func (l *AppLogger) Info(processID, functionName, message string, metadata interface{}) {
	l.log.Info(message,
		zap.String("process_id", processID),
		zap.String("function_name", functionName),
		zap.Any("metadata", metadata),
	)
}

func (l *AppLogger) Warn(processID, functionName, message string, metadata interface{}) {
	l.log.Warn(message,
		zap.String("process_id", processID),
		zap.String("function_name", functionName),
		zap.Any("metadata", metadata),
	)
}

func (l *AppLogger) Error(processID, functionName, message string, err error) {
	l.log.Error(message,
		zap.String("process_id", processID),
		zap.String("function_name", functionName),
		zap.Error(err),
	)
}
