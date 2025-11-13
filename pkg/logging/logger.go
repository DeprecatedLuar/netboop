package logging

import (
	"fmt"
	"io"
	"os"
)

type Logger struct {
	debug  bool
	log    bool
	output io.Writer
}

var defaultLogger = &Logger{
	debug:  false,
	log:    false,
	output: os.Stderr,
}

func SetDebug(enabled bool) {
	defaultLogger.debug = enabled
	if enabled {
		defaultLogger.log = true
	}
}

func SetLog(enabled bool) {
	defaultLogger.log = enabled
}

func IsDebugEnabled() bool {
	return defaultLogger.debug
}

func Debug(format string, args ...interface{}) {
	if defaultLogger.debug {
		fmt.Fprintf(defaultLogger.output, "[DEBUG] "+format+"\n", args...)
	}
}

func Info(format string, args ...interface{}) {
	if defaultLogger.log || defaultLogger.debug {
		fmt.Fprintf(defaultLogger.output, "[INFO] "+format+"\n", args...)
	}
}

func Error(format string, args ...interface{}) {
	fmt.Fprintf(defaultLogger.output, "[ERROR] "+format+"\n", args...)
}
