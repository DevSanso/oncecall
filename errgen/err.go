package errgen

import (
	"errors"
	"fmt"
	"strings"
)

type FnPcError struct {
	funcName    string
	fileAndLine string
	pkgName     string
	message     string
	realErr     error
	isCritical  bool
}

func (*FnPcError) pos(cur *FnPcError) string {
	return fmt.Sprintf("%s:%s:%s", cur.fileAndLine, cur.pkgName, cur.funcName)
}

func (w *FnPcError) Pos() string {
	return w.pos(w)
}

func (w *FnPcError) FirstCall() (pos string, msg string, realErr error) {
	var cur error = w.realErr
	if cur == nil {
		return w.LastCall()
	}

	var temp *FnPcError
	for errors.As(cur, &temp) {
		if temp.realErr != nil {
			cur = temp.realErr
			continue
		}
	}

	if temp == nil {
		return w.Pos(), w.message, nil
	}

	return w.pos(temp), temp.message, temp.realErr
}

func (w *FnPcError) LastCall() (pos string, msg string, realErr error) {
	_, _, firstCallErr := w.FirstCall()
	return w.Pos(), w.message, firstCallErr
}

func (w *FnPcError) IsCritical() bool {
	if w.isCritical {
		return true
	}

	var cur error = w.realErr
	var temp *FnPcError

	for errors.As(cur, &temp) {
		if temp.realErr != nil {
			if temp.isCritical {
				return true
			}
			cur = temp.realErr
			continue
		} else {
			break
		}
	}

	return false
}

func (w *FnPcError) Error() string {
	var builder strings.Builder
	var realErr = ""
	var stacksize = 1
	var cur error = w.realErr

	builder.WriteString(fmt.Sprintf("[pkg:%s,fn:%s,file:%s]", w.pkgName, w.funcName, w.fileAndLine))

	if cur == nil {
		if w.realErr != nil {
			realErr = w.realErr.Error()
		} else {
			realErr = "<empty>"
		}

		builder.WriteString(fmt.Sprintf("\n(stack:1, critical:%t, catch:%s, msg:%s)", w.isCritical, realErr, w.message))
	} else {
		var temp *FnPcError
		var isCritical = w.isCritical
		var criticalStackSize = -1

		for errors.As(cur, &temp) {
			if temp.realErr != nil {
				cur = temp.realErr
				stacksize += 1
				if temp.isCritical {
					isCritical = true
					criticalStackSize = stacksize
				}
				continue
			} else {
				break
			}
		}

		if temp != nil {
			var realErrMsg = ""

			if temp.realErr != nil {
				realErr = temp.realErr.Error()
			} else {
				realErr = "<empty>"
			}
			realErrMsg = temp.message

			builder.WriteString(fmt.Sprintf("\n(stack:%d, critical(is:%t, stack:%d), catch(file:%s,fn:%s,catch:%s, msg:%s), msg:%s)",
				stacksize, isCritical, criticalStackSize, temp.fileAndLine, temp.funcName, realErr, realErrMsg, w.message))
		} else {
			if w.realErr != nil {
				realErr = w.realErr.Error()
			} else {
				realErr = "<empty>"
			}
			if isCritical {
				criticalStackSize = stacksize
			}
			builder.WriteString(fmt.Sprintf("\n(stack:%d, critical(is:%t, stack:%d), catch:%s, msg:%s)",
				stacksize, isCritical, criticalStackSize, realErr, w.message))
		}
	}

	return builder.String()
}

func newfnPcError(err error, isCritical bool, funcName, fileAndLine, pkgName, format string, args ...any) *FnPcError {
	newErr := &FnPcError{}
	newErr.fileAndLine = fileAndLine
	newErr.pkgName = pkgName
	newErr.funcName = funcName
	newErr.message = fmt.Sprintf(format, args...)
	newErr.realErr = err
	newErr.isCritical = isCritical

	return newErr
}

var _ error = (*FnPcError)(nil)
