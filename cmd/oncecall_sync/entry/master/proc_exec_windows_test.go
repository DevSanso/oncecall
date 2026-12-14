package master

import (
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"testing"

	"oncecall/cmd/oncecall_sync/entry/vo"
)

func TestProcManagerStart(t *testing.T) {
	file, deferFn := testCreateTmpFile("param($arg1, $arg2)\nStart-Sleep -Seconds 30", ".ps1")
	defer deferFn()

	pm := testNewProcManager("powershell.exe", "-NoProfile",
		"-NonInteractive",
		"-File",
		file)

	group := "test-group"
	ident := "worker-1"

	pid, err := pm.Start(group, ident)
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if pid <= 0 {
		t.Fatalf("invalid PID: %d", pid)
	}

	if !pm.Alive(group, ident) {
		t.Fatal("process should be alive")
	}

	if len(pm.List()) != 1 {
		t.Fatalf("expected 1 process, got %d", len(pm.List()))
	}

	if err := pm.Kill(group, ident); err != nil {
		t.Fatalf("Kill failed: %v", err)
	}

	if pm.Alive(group, ident) {
		t.Fatal("process should be dead")
	}

	if len(pm.List()) != 0 {
		t.Fatalf("expected empty process list, got %d", len(pm.List()))
	}
}

func TestProcManagerMultipleProcesses(t *testing.T) {
	file, deferFn := testCreateTmpFile("param($arg1, $arg2)\nStart-Sleep -Seconds 30", ".ps1")
	defer deferFn()

	pm := testNewProcManager("powershell.exe", "-NoProfile",
		"-NonInteractive",
		"-File",
		file)

	group := "test-group"

	pid1, err := pm.Start(group, "worker-1")
	if err != nil {
		t.Fatalf("Start worker-1 failed: %v", err)
	}

	pid2, err := pm.Start(group, "worker-2")
	if err != nil {
		t.Fatalf("Start worker-2 failed: %v", err)
	}

	if pid1 == pid2 {
		t.Fatal("process PIDs must be different")
	}

	if !pm.Alive(group, "worker-1") {
		t.Fatal("worker-1 should be alive")
	}

	if !pm.Alive(group, "worker-2") {
		t.Fatal("worker-2 should be alive")
	}

	list := pm.List()

	if len(list) != 2 {
		t.Fatalf("expected 2 processes, got %d", len(list))
	}

	if err := pm.Kill(group, "worker-1"); err != nil {
		t.Fatalf("Kill worker-1 failed: %v", err)
	}

	if pm.Alive(group, "worker-1") {
		t.Fatal("worker-1 should be dead")
	}

	if !pm.Alive(group, "worker-2") {
		t.Fatal("worker-2 should still be alive")
	}

	list = pm.List()

	if len(list) != 1 {
		t.Fatalf("expected 1 process, got %d", len(list))
	}

	if err := pm.Kill(group, "worker-2"); err != nil {
		t.Fatalf("Kill worker-2 failed: %v", err)
	}

	if pm.Alive(group, "worker-2") {
		t.Fatal("worker-2 should be dead")
	}

	if len(pm.List()) != 0 {
		t.Fatal("process list should be empty")
	}
}

func TestProcManagerList(t *testing.T) {
	file, deferFn := testCreateTmpFile("param($arg1, $arg2)\nStart-Sleep -Seconds 30", ".ps1")
	defer deferFn()

	pm := testNewProcManager("powershell.exe", "-NoProfile",
		"-NonInteractive",
		"-File",
		file)

	if len(pm.List()) != 0 {
		t.Fatal("initial process list should be empty")
	}

	_, err := pm.Start("group-1", "worker-1")
	if err != nil {
		t.Fatal(err)
	}

	_, err = pm.Start("group-1", "worker-2")
	if err != nil {
		t.Fatal(err)
	}

	_, err = pm.Start("group-2", "worker-1")
	if err != nil {
		t.Fatal(err)
	}

	expected := []vo.SyncdIdent{
		{Group: "group-1", Ident: "worker-1"},
		{Group: "group-1", Ident: "worker-2"},
		{Group: "group-2", Ident: "worker-1"},
	}

	actual := pm.List()

	if len(actual) != len(expected) {
		t.Fatalf("expected %d processes, got %d", len(expected), len(actual))
	}

	for _, e := range expected {
		found := false

		for _, a := range actual {
			if reflect.DeepEqual(e, a) {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("process not found: %+v", e)
		}
	}

	for _, item := range expected {
		if err := pm.Kill(item.Group, item.Ident); err != nil {
			t.Errorf("Kill failed: %v", err)
		}
	}
}

func TestProcManagerKillNotFound(t *testing.T) {
	file, deferFn := testCreateTmpFile("param($arg1, $arg2)\nStart-Sleep -Seconds 30", ".ps1")
	defer deferFn()

	pm := testNewProcManager("powershell.exe", "-NoProfile",
		"-NonInteractive",
		"-File",
		file)

	err := pm.Kill("unknown-group", "unknown-worker")

	if err == nil {
		t.Fatal("expected error for unknown process")
	}
}

func TestProcManagerAliveNotFound(t *testing.T) {
	file, deferFn := testCreateTmpFile("param($arg1, $arg2)\nStart-Sleep -Seconds 30", ".ps1")
	defer deferFn()

	pm := testNewProcManager("powershell.exe", "-NoProfile",
		"-NonInteractive",
		"-File",
		file)

	if pm.Alive("unknown-group", "unknown-worker") {
		t.Fatal("unknown process should not be alive")
	}
}

func TestProcManagerParentPID(t *testing.T) {
	file, deferFn := testCreateTmpFile("param($arg1, $arg2)\nStart-Sleep -Seconds 30", ".ps1")
	defer deferFn()

	pm := testNewProcManager("powershell.exe", "-NoProfile",
		"-NonInteractive",
		"-File",
		file)

	pid, err := pm.Start("test-group", "worker-1")
	if err != nil {
		t.Fatal(err)
	}

	ppid, err := pm.readPPID(pid)
	if err != nil {
		t.Fatal(err)
	}

	if ppid != os.Getpid() {
		t.Fatalf("expected PPID %d, got %d", os.Getpid(), ppid)
	}

	if err := pm.Kill("test-group", "worker-1"); err != nil {
		t.Fatal(err)
	}
}

func TestProcManagerExistsProcPid(t *testing.T) {
	file, deferFn := testCreateTmpFile("param($arg1, $arg2)\nStart-Sleep -Seconds 30", ".ps1")
	defer deferFn()

	pm := testNewProcManager("powershell.exe", "-NoProfile",
		"-NonInteractive",
		"-File",
		file)

	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "Start-Sleep -Seconds 30")

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()

	exists, err := pm.existsProcPid(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}

	if !exists {
		t.Fatal("process should exist")
	}

	exists, err = pm.existsProcPid(9999999)
	if err != nil {
		t.Fatal(err)
	}

	if exists {
		t.Fatal("invalid PID should not exist")
	}
}

func TestProcManagerReadPPID(t *testing.T) {
	file, deferFn := testCreateTmpFile("param($arg1, $arg2)\nStart-Sleep -Seconds 30", ".ps1")
	defer deferFn()

	pm := testNewProcManager("powershell.exe", "-NoProfile",
		"-NonInteractive",
		"-File",
		file)

	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "Start-Sleep -Seconds 30")

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	ppid, err := pm.readPPID(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}

	if ppid != os.Getpid() {
		t.Fatalf("expected PPID %d, got %d", os.Getpid(), ppid)
	}
}

func TestProcManagerConcurrent(t *testing.T) {
	file, deferFn := testCreateTmpFile("param($arg1, $arg2)\nStart-Sleep -Seconds 30", ".ps1")
	defer deferFn()

	pm := testNewProcManager("powershell.exe", "-NoProfile",
		"-NonInteractive",
		"-File",
		file)

	const count = 5

	errCh := make(chan error, count)

	for i := 0; i < count; i++ {
		go func(i int) {
			ident := fmt.Sprintf("worker-%d", i)

			_, err := pm.Start("test-group", ident)
			if err != nil {
				errCh <- err
				return
			}

			if !pm.Alive("test-group", ident) {
				errCh <- fmt.Errorf("%s is not alive", ident)
				return
			}

			errCh <- nil
		}(i)
	}

	for i := 0; i < count; i++ {
		if err := <-errCh; err != nil {
			t.Error(err)
		}
	}

	for i := 0; i < count; i++ {
		ident := fmt.Sprintf("worker-%d", i)

		if err := pm.Kill("test-group", ident); err != nil {
			t.Errorf("Kill %s failed: %v", ident, err)
		}
	}

	if len(pm.List()) != 0 {
		t.Fatalf("expected empty process list, got %d", len(pm.List()))
	}
}
