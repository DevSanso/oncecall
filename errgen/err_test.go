package errgen

import (
	"fmt"
	"io"
	"testing"
)

func TestErr(t *testing.T) {
	firstErr := ErrG.NewError(io.ErrUnexpectedEOF, "%s", "testing")
	fmt.Println(firstErr.Error())
	fmt.Println("")

	secondErr := ErrG.NewError(firstErr, "%s", "testing2")
	fmt.Println(secondErr.Error())
	fmt.Println("")

	tErr := ErrG.NewError(secondErr, "%s", "testing3")
	fmt.Println(tErr.Error())
	fmt.Println("")

	fourErr := ErrG.NewError(firstErr, "%s", "testing4")
	fmt.Println(fourErr.Error())
	fmt.Println("")
}
