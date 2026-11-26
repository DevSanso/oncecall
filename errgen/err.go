package errgen

import (
	"errors"
	"fmt"
	"strings"
)

type fnPcError struct {
	funcName    string
	fileAndLine string
	pkgName    string
	message     string
	realErr     error
}

func (w fnPcError) Error() string {
	var builder strings.Builder
	var realErrMsg = ""
	var stacksize = 1
	var cur error = w.realErr

	builder.WriteString(fmt.Sprintf("[pkg:%s,fn:%s,file:%s]", w.pkgName,w.funcName, w.fileAndLine))
	
	if cur == nil {
		if w.realErr != nil {
		realErrMsg = w.realErr.Error()
		} else {
			realErrMsg = "<empty>"
		}
		builder.WriteString(fmt.Sprintf("\n(stack:1, catch:%s, msg:%s)", realErrMsg, w.message))
	} else {
		var temp *fnPcError
		for errors.As(cur, &temp) {
			if temp.realErr != nil {
				cur = temp.realErr
				stacksize += 1
				continue
			}
		}

		if temp != nil {
			if temp.realErr != nil {
				realErrMsg = temp.realErr.Error()
			} else {
				realErrMsg = "<empty>"
			}
			
			builder.WriteString(fmt.Sprintf("\n(stack:%d, catch(file:%s,fn:%s,catch:%s), msg:%s)", stacksize, temp.fileAndLine, temp.funcName, realErrMsg, w.message))
		} else {
			if w.realErr != nil {
				realErrMsg = w.realErr.Error()
			} else {
				realErrMsg = "<empty>"
			}
			builder.WriteString(fmt.Sprintf("\n(stack:%d, catch:%s, msg:%s)", stacksize, realErrMsg, w.message))
		}
		
	}

	return builder.String()
}

func newfnPcError(err error, funcName, fileAndLine, pkgName, format string, args ...any) *fnPcError {
	newErr := &fnPcError{}
	newErr.fileAndLine = fileAndLine
	newErr.pkgName = pkgName
	newErr.funcName = funcName
	newErr.message = fmt.Sprintf(format, args...)
	newErr.realErr = err

	return newErr
}

var _ error = (*fnPcError)(nil)
