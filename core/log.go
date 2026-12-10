package core

import (
	"io"
	"strings"

	suiLog "github.com/flf21/s-ui/logger"

	"github.com/sagernet/sing-box/log"
)

type PlatformWriter struct{}

func (p PlatformWriter) DisableColors() bool {
	return true
}

func (p PlatformWriter) WriteMessage(level log.Level, message string) {
	msg := strings.TrimRight(message, "\r\n")
	switch level {
	case log.LevelInfo:
		suiLog.Info(msg)
	case log.LevelWarn:
		suiLog.Warning(msg)
	case log.LevelPanic, log.LevelFatal, log.LevelError:
		suiLog.Error(msg)
	default:
		suiLog.Debug(msg)
	}
}

func NewFactory(options log.Options) (log.Factory, error) {
	if options.DefaultWriter == nil {
		options.DefaultWriter = io.Discard
	}
	if options.PlatformWriter == nil {
		options.PlatformWriter = PlatformWriter{}
	}
	return log.New(options)
}
