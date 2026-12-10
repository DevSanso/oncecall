package connection

import (
	"context"
	"io"
	"oncecall/connpool/internal/utils"
	"oncecall/connpool/types"
	"oncecall/errgen"

	"os/exec"
	"sync"
	"sync/atomic"
)

type localShConn struct {
	connUtils     utils.ShUtils
	isCloseFlag   atomic.Bool
	isInteractive bool

	splitChar   string
	newlineChar string

	inputNextLineChar string
	inputDivisionChar string

	shMutex sync.Mutex

	interactive struct {
		proc   *exec.Cmd
		stdin  io.WriteCloser
		stdout io.ReadCloser

		outputEndChar string
		inputEndChar  string
	}

	nonInteractive struct {
		execPath string
		args     []string
	}
}

func NewLocalShConn(isInteractive bool, execPath, outputSplitChar, outputNewlineChar, inputNextLineChar, inputDivisionChar, inputEndChar, outputEndChar string, args ...string) (types.Conn, error) {
	c := &localShConn{
		isCloseFlag:       atomic.Bool{},
		splitChar:         outputSplitChar,
		newlineChar:       outputNewlineChar,
		inputNextLineChar: inputNextLineChar,
		inputDivisionChar: inputDivisionChar,
		isInteractive:     isInteractive,
		shMutex:           sync.Mutex{},
		connUtils:         utils.ShUtils{},
	}

	if isInteractive {
		cmd := exec.Command(execPath, args...)
		stdin, stdinErr := cmd.StdinPipe()
		if stdinErr != nil {
			return nil, errgen.ErrG.NewError(stdinErr, "exec stdin failed : %s", execPath)
		}

		stdout, stdoutErr := cmd.StdoutPipe()
		if stdoutErr != nil {
			return nil, errgen.ErrG.NewError(stdoutErr, "exec stdout failed : %s", execPath)
		}

		if startErr := cmd.Start(); startErr != nil {
			return nil, errgen.ErrG.NewError(startErr, "start failed : %s", execPath)
		}

		c.interactive.proc = cmd
		c.interactive.stdin = stdin
		c.interactive.stdout = stdout
		c.interactive.inputEndChar = inputEndChar
		c.interactive.outputEndChar = outputEndChar
	} else {
		c.nonInteractive.execPath = execPath
		c.nonInteractive.args = args
	}

	return c, nil

}

func (l *localShConn) RunFetch(ctx context.Context, arg *types.FetchArgs, callback func(rows []any, name []string, ty []types.ConnPoolColType) error) error {
	rows, name, ty, err := l.RunQuery(ctx, &types.QueryArgs{
		Query: arg.Query,
		Args:  arg.Args,
	})
	if err != nil {
		return errgen.ErrG.NewError(err, "run query fetch failed : %s", arg.Query)
	}

	for _, row := range rows {
		if callbackErr := callback(row, name, ty); callbackErr != nil {
			return errgen.ErrG.NewError(callbackErr, "callback failed : %s", arg.Query)
		}
	}

	return nil
}

func (l *localShConn) RunExecute(ctx context.Context, arg *types.ExecArgs) error {
	if l.isCloseFlag.Load() {
		return errgen.ErrG.NewError(nil, "exec closed : %s", l.interactive.proc.Path)
	}
	l.shMutex.Lock()
	defer l.shMutex.Unlock()

	if l.isInteractive {
		_, writeErr := l.interactive.stdin.Write(l.connUtils.MakeParam(l.inputNextLineChar,
			l.inputDivisionChar, l.interactive.inputEndChar, arg))

		if writeErr != nil {
			return errgen.ErrG.NewError(writeErr, "process write error, %s", l.interactive.proc.Path)
		}
	} else {
		cmd := exec.Command(l.nonInteractive.execPath, l.nonInteractive.args...)
		stdoutErr := cmd.Start()
		if stdoutErr != nil {
			return errgen.ErrG.NewError(stdoutErr, "interactive exec failed : %s", l.nonInteractive.execPath)
		}
	}
	return nil
}

func (l *localShConn) RunQuery(ctx context.Context, arg *types.QueryArgs) (rows [][]any, name []string, ty []types.ConnPoolColType, err error) {
	if l.isCloseFlag.Load() {
		return nil, nil, nil, errgen.ErrG.NewError(nil, "exec closed : %s", l.interactive.proc.Path)
	}

	l.shMutex.Lock()
	defer l.shMutex.Unlock()

	if l.isInteractive {
		_, writeErr := l.interactive.stdin.Write(l.connUtils.MakeParam(l.inputNextLineChar,
			l.inputDivisionChar, l.interactive.inputEndChar, &types.ExecArgs{Args: [][]any{arg.Args}}))
		if writeErr != nil {
			return nil, nil, nil, errgen.ErrG.NewError(writeErr, "process write error, %s", l.interactive.proc.Path)
		}
		rows, name, err = l.connUtils.ParseResponseFromReader(l.interactive.stdout, l.newlineChar, l.splitChar, l.interactive.outputEndChar)
		if err != nil {
			err = errgen.ErrG.NewError(err, "parse failed response %s", l.interactive.proc.Path)
		}

		if len(rows) <= 0 {
			return nil, nil, nil, errgen.ErrG.NewError(nil, "not exists")
		}

		ty = make([]types.ConnPoolColType, len(rows[0]))
		for idx := range len(rows[0]) {
			ty[idx] = types.ConnPoolColTypeText
		}

	} else {
		cmd := exec.Command(l.nonInteractive.execPath, l.nonInteractive.args...)
		stdoutData, stdoutErr := cmd.Output()
		if stdoutErr != nil {
			return nil, nil, nil, errgen.ErrG.NewError(stdoutErr, "non interactive exec failed : %s", l.nonInteractive.execPath)
		}

		rows, name = l.connUtils.ParseResponse(string(stdoutData), l.newlineChar, l.splitChar)

		if len(rows) <= 0 {
			return nil, nil, nil, errgen.ErrG.NewError(nil, "not exists")
		}

		ty = make([]types.ConnPoolColType, len(rows[0]))
		for idx := range len(rows[0]) {
			ty[idx] = types.ConnPoolColTypeText
		}
		err = nil
	}
	return
}

func (l *localShConn) Close() error {
	if l.isCloseFlag.Load() {
		return errgen.ErrG.NewError(nil, "exec closed : %s", l.interactive.proc.Path)
	}

	l.shMutex.Lock()
	defer l.shMutex.Unlock()

	if l.isInteractive {
		_ = l.interactive.stdin.Close()
		_ = l.interactive.stdout.Close()
		_ = l.interactive.proc.Process.Kill()
		_, _ = l.interactive.proc.Process.Wait()
	}
	l.isCloseFlag.Store(true)
	return nil
}
