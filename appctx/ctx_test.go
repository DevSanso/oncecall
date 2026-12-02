package appctx

import (
	std "context"
	"fmt"
	"io"
	"oncecall/errgen"
	"oncecall/msg"
	"testing"
)

func teststackContext(c *CustomContext) {
	c.InsertMsg(nil, CustomContextMsg{
		Target: msg.COMMON_TAGET,
		Code: msg.COMMON_CONTEXT_WRAP_ERROR_TOP_IS_DUMMY_CODE,
	}, CustomContextLogFormat{
		Fmt: "testing 1 %s %d",
		Args: []any{"dddad", 1213},
	})
}
func TestContext(t *testing.T) {
	ctx := WithStdContext(std.Background())
	teststackContext(ctx)
	
	ctx.InsertMsg(nil, CustomContextMsg{
		Target: msg.COMMON_TAGET,
		Code: msg.COMMON_DUMMY_W,
	}, CustomContextLogFormat{
		Fmt: "testing 2 %s %d",
		Args: []any{"dddad", 1213},
	})
	fmt.Printf("%s\n",ctx.Err())
}


func TestOtherErrContext(t *testing.T) {
	ctx := WithStdContext(std.Background())
	
	
	ctx.InsertMsg(errgen.ErrG.NewError(io.ErrClosedPipe, "testing 11"), CustomContextMsg{
		Target: msg.COMMON_TAGET,
		Code: msg.COMMON_DUMMY_W,
	}, CustomContextLogFormat{
		Fmt: "testing 2 %s %d",
		Args: []any{"dddad", 1213},
	})
	fmt.Printf("%s\n",ctx.Err())
}

func TestNilErrContext(t *testing.T) {
	ctx := WithStdContext(std.Background())
	
	ctx.InsertMsg(errgen.ErrG.NewError(io.ErrClosedPipe, "testing 11"), CustomContextMsg{
		Target: msg.COMMON_TAGET,
		Code: msg.COMMON_DUMMY_W,
	}, CustomContextLogFormat{
		Fmt: "testing 2",
		Args: nil,
	})
	
	fmt.Printf("%s\n",ctx.Err())
}


func TestOtherPushErrContext(t *testing.T) {
	ctx := WithStdContext(std.Background())
	
	
	ctx.InsertMsg(errgen.ErrG.NewError(io.ErrClosedPipe, "testing 11"), CustomContextMsg{
		Target: msg.COMMON_TAGET,
		Code: msg.COMMON_DUMMY_W,
	}, CustomContextLogFormat{
		Fmt: "testing 2",
		Args: nil,
	})

	ctx.InsertMsg(errgen.ErrG.NewError(io.ErrShortWrite, "testing 1231"), CustomContextMsg{
		Target: msg.COMMON_TAGET,
		Code: msg.COMMON_DUMMY_W,
	}, CustomContextLogFormat{
		Fmt: "testing 31",
		Args: nil,
	})
	
	fmt.Printf("%s\n",ctx.Err())
}



func TestErrGPushErrContext(t *testing.T) {
	ctx := WithStdContext(std.Background())

	catchE := (func() error {
		return errgen.ErrG.NewError(io.ErrClosedPipe, "testing 11")
	})()

	ctx.InsertMsg(errgen.ErrG.NewError(catchE, "testing 1231"), CustomContextMsg{
		Target: msg.COMMON_TAGET,
		Code: msg.COMMON_DUMMY_W,
	}, CustomContextLogFormat{
		Fmt: "testing 31",
		Args: nil,
	})
	
	fmt.Printf("%s\n",ctx.Err())
}