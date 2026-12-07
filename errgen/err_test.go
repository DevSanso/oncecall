package errgen

import (
	"errors"
	"fmt"
	"io"
	"testing"
)

func TestErr(t *testing.T) {
	firstErr := ErrG.NewError(io.ErrUnexpectedEOF, "is tesintg")
	fmt.Println(firstErr.Error())
	fmt.Println("")

	secondErr := ErrG.NewError(firstErr, "%s", "testing2")
	fmt.Println(secondErr.Error())
	fmt.Println("")

	tErr := ErrG.NewError(secondErr, "%s", "testing3")
	fmt.Println(tErr.Error())
	fmt.Println("")

	fourErr := ErrG.NewErrorNoInterfaceSkip(1, firstErr, "%s", "testing4")
	fmt.Println(fourErr.Error())
	fmt.Println("")

	var temp *FnPcError
	if !errors.As(fourErr, &temp) {
		panic("")
	}

	fmt.Println(temp.Pos())
	{
		pos, msg, err := temp.FirstCall()
		fmt.Printf("%s %s %s\n", pos, msg, err)
	}

	{
		pos, msg, err := temp.LastCall()
		fmt.Printf("%s %s %s\n", pos, msg, err)
	}
}

func TestCriticalErr(t *testing.T) {
	firstErr := ErrG.NewError(io.ErrUnexpectedEOF, "is tesintg")
	fmt.Println(firstErr.Error())
	fmt.Println("")

	secondErr := ErrG.NewCriticalError(firstErr, "%s", "testing2")
	fmt.Println(secondErr.Error())
	fmt.Println("")

	tErr := ErrG.NewError(secondErr, "%s", "testing3")
	fmt.Println(tErr.Error())
	fmt.Println("")

	var temp *FnPcError
	if !errors.As(tErr, &temp) {
		panic("")
	}

	if !temp.IsCritical() {
		t.Fatal("IsCritical not error")
	}

	t.Log(tErr.Error())

}
