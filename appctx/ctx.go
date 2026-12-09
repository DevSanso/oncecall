package appctx

import (
	std "context"
	"fmt"
	"oncecall/errgen"
	"oncecall/msg"
	"strings"
	"time"
)

type ccError struct {
	firstDesc msg.MessageDesc

	fnErr *errgen.FnPcError
}

func (c *ccError) Error() string {
	buf := strings.Builder{}
	buf.WriteString(fmt.Sprintf("{first (%s), code:%d, name:%s, desc:%s}\n", c.firstDesc.Level, c.firstDesc.Code, c.firstDesc.Name, c.firstDesc.Text))
	if c.fnErr != nil {
		buf.WriteString(c.fnErr.Error())
	} else {
		buf.WriteString("<None>")
	}

	return buf.String()
}

type CustomContext struct {
	base std.Context
	err  *ccError
}

type CustomContextMsg struct {
	Target msg.MessageTarget
	Code   msg.MessageCode
}

type CustomContextLogFormat struct {
	Fmt  string
	Args []any
}

func WithStdContext(ctx std.Context) *CustomContext {
	return &CustomContext{base: ctx, err: &ccError{}}
}

func (c *CustomContext) InsertMsg(err error, message CustomContextMsg, logData CustomContextLogFormat) {
	desc := msg.GetMessage(message.Target, message.Code)

	if c.err.fnErr == nil {
		c.err.firstDesc = desc
		c.err.fnErr = errgen.ErrG.NewErrorNoInterfaceSkip(2, err, logData.Fmt, logData.Args...)
	} else {
		c.err.fnErr = errgen.ErrG.NewErrorNoInterfaceSkip(2, c.err.fnErr, logData.Fmt, logData.Args...)
	}
}

func (c *CustomContext) Level() (first msg.MessageLevel) {
	return c.err.firstDesc.Level
}

func (c *CustomContext) IsErr() bool {
	return c.err.firstDesc.Level == msg.E || c.err.firstDesc.Level == msg.C
}

func (c *CustomContext) Deadline() (deadline time.Time, ok bool) {

	return c.base.Deadline()
}

func (c *CustomContext) Done() <-chan struct{} {
	return c.base.Done()
}

func (c *CustomContext) Err() error {
	if c.err.fnErr != nil {
		return c.err
	}

	return nil
}

func (c *CustomContext) Value(key any) any {
	return c.base.Value(key)
}

var _ std.Context = (*CustomContext)(nil)
