package log

import (
	"context"
	"fmt"
	"oncecall/connpool/types"
	"oncecall/utils/generic"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

type ConnLoggerExtension struct {
	ConnFn      func() (types.ConnPoolCloser, error)
	InsertCmd   string
	PollingTime time.Duration
	System      string
	Group       string
	Ident       string

	initMutex  sync.Mutex
	initFlag   atomic.Bool
	once       sync.Once
	lastCall   time.Time
	loggerConn types.ConnPoolCloser

	buffer     [][]any
	bufferLock sync.Mutex
}

func (n *ConnLoggerExtension) init() {
	if n.initFlag.Load() {
		return
	}

	n.initMutex.Lock()
	defer func() {
		n.initMutex.Unlock()
		n.initFlag.Store(true)
	}()

	if n.initFlag.Load() {
		return
	}

	n.once.Do(func() {
		loggerConn, loggerErr := n.ConnFn()

		if loggerErr != nil {
			panic("ConnLoggerExtension Init Panic: " + loggerErr.Error())
		}
		n.loggerConn = loggerConn
	})
}
func (n *ConnLoggerExtension) pushMessageFromMemory(level string, msg string, param ...any) {
	pc, file, line, ok := runtime.Caller(2)
	if !ok {
		panic("ConnLoggerExtension get failed runtime.Caller")
	}
	fn := runtime.FuncForPC(pc)

	var groupPtr *string = nil
	var identPtr *string = nil

	if n.Group != "" {
		groupPtr = &n.Group
	}
	if n.Ident != "" {
		identPtr = &n.Ident
	}

	n.bufferLock.Lock()
	n.buffer = generic.FixAppend(n.buffer, []any{
		time.Now().UnixMilli(),
		n.System,
		groupPtr,
		identPtr,
		level,
		fmt.Sprintf(msg, param),
		fn.Name(),
		file,
		line,
	}, 1000)
	n.bufferLock.Unlock()
}

func (n *ConnLoggerExtension) pushMessageFromDB() {
	timeCtx, cancel := context.WithTimeout(context.Background(), time.Millisecond*100)
	defer cancel()
	n.bufferLock.Lock()

	_ = n.loggerConn.RunExecute(timeCtx, &types.ExecArgs{
		Query:         n.InsertCmd,
		Args:          n.buffer,
		IsTransaction: true,
	})

	clear(n.buffer)
	if len(n.buffer) > 10000 {
		n.buffer = make([][]any, 0, 1000)
	}
	n.buffer = n.buffer[:0]

	n.bufferLock.Unlock()
}

func (n *ConnLoggerExtension) Debug(msg string, param ...any) {
	n.init()

	if time.Since(n.lastCall).Milliseconds() < n.PollingTime.Milliseconds() {
		n.pushMessageFromMemory("debug", msg, param)
	} else {
		n.pushMessageFromDB()
		n.lastCall = time.Now()
	}
}

func (n *ConnLoggerExtension) Info(msg string, param ...any) {
	n.init()

	if time.Since(n.lastCall).Milliseconds() < n.PollingTime.Milliseconds() {
		n.pushMessageFromMemory("info", msg, param)
	} else {
		n.pushMessageFromDB()
		n.lastCall = time.Now()
	}
}

func (n *ConnLoggerExtension) Warn(msg string, param ...any) {
	n.init()

	if time.Since(n.lastCall).Milliseconds() < n.PollingTime.Milliseconds() {
		n.pushMessageFromMemory("warn", msg, param)
	} else {
		n.pushMessageFromDB()
		n.lastCall = time.Now()
	}
}

func (n *ConnLoggerExtension) Error(msg string, param ...any) {
	n.init()

	if time.Since(n.lastCall).Milliseconds() < n.PollingTime.Milliseconds() {
		n.pushMessageFromMemory("error", msg, param)
	} else {
		n.pushMessageFromDB()
		n.lastCall = time.Now()
	}
}

func (n *ConnLoggerExtension) Close() error {
	return n.loggerConn.Close()
}

var _ LoggerExtension[any] = (*ConnLoggerExtension)(nil)
