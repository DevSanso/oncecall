package errgen

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
)

type errorGen struct {
	once               sync.Once
	projectRootALLPath string
	projectRootDir     string
}

func (m *errorGen) getPackagePath(stack int) (funcName, fileAndLine, packagePath string) {
	pc, file, line, ok := runtime.Caller(stack)
	if !ok {
		panic("broken runtime caller, system panic")
	}

	if os.PathSeparator != '/' {
		file = strings.ReplaceAll(file, string(os.PathSeparator), "/")
	}

	ptr := strings.Split(file[len(m.projectRootALLPath):], "/")
	if len(ptr) >= 2 {
		packagePath = ptr[len(ptr)-2]
	} else {
		packagePath = "/"
	}
	fileAndLine = fmt.Sprintf("%s:%d", ptr[len(ptr)-1], line)
	funcName = strings.Replace(runtime.FuncForPC(pc).Name(), m.projectRootDir+"/"+packagePath+".", "", 1)
	return
}

func (m *errorGen) NewError(err error, format string, args ...any) error {
	fn, fileLine, packageName := m.getPackagePath(2)
	return newfnPcError(err, false, fn, fileLine, packageName, format, args...)
}

func (m *errorGen) NewCriticalError(err error, format string, args ...any) error {
	fn, fileLine, packageName := m.getPackagePath(2)
	return newfnPcError(err, true, fn, fileLine, packageName, format, args...)
}

func (m *errorGen) NewErrorNoInterfaceSkip(skip int, err error, format string, args ...any) *FnPcError {
	fn, fileLine, packageName := m.getPackagePath(skip + 1)
	return newfnPcError(err, false, fn, fileLine, packageName, format, args...)
}

var (
	ErrG = errorGen{once: sync.Once{}, projectRootALLPath: ""}
)

func init() {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		err := errors.New("failed to get caller, err filename")
		panic(err)
	}

	ErrG.once.Do(func() {
		p := "/errgen/match.go"
		if os.PathSeparator != '/' {
			file = strings.ReplaceAll(file, string(os.PathSeparator), "/")
		}
		ErrG.projectRootALLPath = strings.Replace(file, p, "", 1)
		sp := strings.Split(ErrG.projectRootALLPath, "/")
		ErrG.projectRootDir = sp[len(sp)-1]
	})
}
