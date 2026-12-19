package log

import (
	"fmt"
	"runtime"
	"strconv"
	"testing"
)

type TestCaseLogLoggerExtension struct {
	T *testing.T
}

func (n *TestCaseLogLoggerExtension) Debug(msg string, any ...any) {
	_, file, line, _ := runtime.Caller(1)
	n.T.Log( file+ ":" + strconv.Itoa(line) +" DEBUG:" + fmt.Sprintf(msg, any...))
}

func (n *TestCaseLogLoggerExtension) Info(msg string, any ...any) {
	_, file, line, _ := runtime.Caller(1)
	n.T.Log( file+ ":" + strconv.Itoa(line) +" INFO:" + fmt.Sprintf(msg, any...))
}

func (n *TestCaseLogLoggerExtension) Warn(msg string, any ...any) {
	_, file, line, _ := runtime.Caller(1)
	n.T.Log( file+ ":" + strconv.Itoa(line) +" WARN:" + fmt.Sprintf(msg, any...))
}

func (n *TestCaseLogLoggerExtension) Error(msg string, any ...any) {
	_, file, line, _ := runtime.Caller(1)
	n.T.Log( file+ ":" + strconv.Itoa(line) +" ERROR:" + fmt.Sprintf(msg, any...))
}

func (n *TestCaseLogLoggerExtension) Close() error {
	return nil
}
