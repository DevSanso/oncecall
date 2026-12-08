package log

import (
	"fmt"
	"testing"
)

type TestCaseLogLoggerExtension struct {
	T *testing.T
}

func (n *TestCaseLogLoggerExtension) Debug(msg string, any ...any) {
	n.T.Log("DEBUG: " + fmt.Sprintf(msg, any...))
}

func (n *TestCaseLogLoggerExtension) Info(msg string, any ...any) {
	n.T.Log("INFO: " + fmt.Sprintf(msg, any...))
}

func (n *TestCaseLogLoggerExtension) Warn(msg string, any ...any) {
	n.T.Log("WARN: " + fmt.Sprintf(msg, any...))
}

func (n *TestCaseLogLoggerExtension) Error(msg string, any ...any) {
	n.T.Log("ERROR: " + fmt.Sprintf(msg, any...))
}

func (n *TestCaseLogLoggerExtension) Close() error {
	return nil
}
