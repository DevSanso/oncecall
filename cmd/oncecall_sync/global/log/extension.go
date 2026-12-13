package log

import (
	"oncecall/extension/log"
)

var (
	Log struct {
		Conn    log.LoggerExtension[any]
		Plan    log.LoggerExtension[any]
		Entry   log.LoggerExtension[any]
		Gen     log.LoggerExtension[any]
		Process log.LoggerExtension[any]
		Misc    log.LoggerExtension[any]
		Metrics log.LoggerExtension[any]
	}
)
