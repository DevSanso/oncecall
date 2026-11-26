package appctx

import (
	std "context"
	"fmt"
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