package master

import (
	"fmt"
	"maps"
	"oncecall/cmd/oncecall_sync/entry/vo"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/errgen"

	"os"
	"os/exec"
	"slices"
	"sync"
)

type managedProcess struct {
	Cmd *exec.Cmd
	PID int
	Err error
}

type ProcManager interface {
	Start(syncGroup, syncIdent string) (int, error)
	Alive(syncGroup, syncIdent string) bool
	Kill(syncGroup, syncIdent string) error
	List() []vo.SyncdIdent

	readPPID(pid int) (int, error)
	existsProcPid(pid int) (bool, error)
}
type implProcManager struct {
	mu          sync.RWMutex
	rootFlagStr []string
	rootPid     int
	procs       map[vo.SyncdIdent]managedProcess
}

func NewProcManager() ProcManager {

	return &implProcManager{
		procs:       make(map[vo.SyncdIdent]managedProcess, 10),
		rootFlagStr: append(make([]string, 0, 10), os.Args...),
		rootPid:     os.Getpid(),
		mu:          sync.RWMutex{},
	}
}

func (pm *implProcManager) List() []vo.SyncdIdent {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return slices.Collect(maps.Keys(pm.procs))
}

func (pm *implProcManager) Start(syncGroup, syncIdent string) (int, error) {
	exe, err := os.Executable()
	if err != nil {
		return 0, err
	}

	forkParam := append(
		[]string{fmt.Sprintf("--system=%s --syncGroup=%s --syncIdent=%s", config.SyncSystem, syncGroup, syncIdent)},
		pm.rootFlagStr...,
	)

	cmd := exec.Command(exe, forkParam...)
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		return 0, err
	}

	p := managedProcess{
		Cmd: cmd,
		PID: cmd.Process.Pid,
	}

	pm.mu.Lock()
	if pm.procs == nil {
		pm.procs = make(map[vo.SyncdIdent]managedProcess)
	}
	pm.procs[vo.SyncdIdent {Group: syncGroup, Ident: syncIdent}] = p
	pm.mu.Unlock()

	return p.PID, nil
}

func (pm *implProcManager) Alive(syncGroup, syncIdent string) bool {
	pm.mu.RLock()
	p, ok := pm.procs[vo.SyncdIdent {Group: syncGroup, Ident: syncIdent}]
	rootPid := pm.rootPid
	pm.mu.RUnlock()

	if !ok {
		return false
	}

	exists, err := pm.existsProcPid(p.PID)
	if err != nil || !exists {
		return false
	}

	ppid, err := pm.readPPID(p.PID)
	if err != nil {
		return false
	}

	return ppid == rootPid
}

func (pm *implProcManager) Kill(syncGroup, syncIdent string) error {
	pm.mu.RLock()
	p, ok := pm.procs[vo.SyncdIdent {Group: syncGroup, Ident: syncIdent}]
	rootPid := pm.rootPid
	pm.mu.RUnlock()

	if !ok {
		return errgen.ErrG.NewError(
			nil,
			"process not found: %s",
			syncIdent,
		)
	}

	exists, err := pm.existsProcPid(p.PID)
	if err != nil {
		return errgen.ErrG.NewError(err, "check process failed")
	}
	if !exists {
		return errgen.ErrG.NewError(
			nil,
			"process not found: %s",
			syncIdent,
		)
	}

	ppid, err := pm.readPPID(p.PID)
	if err != nil {
		return errgen.ErrG.NewError(err, "read process PPID failed")
	}

	if ppid != rootPid {
		return errgen.ErrG.NewError(
			nil,
			"process parent mismatch: %s",
			syncIdent,
		)
	}

	if err := p.Cmd.Process.Kill(); err != nil {
		return errgen.ErrG.NewError(err, "kill process failed")
	}

	pm.mu.Lock()
	delete(pm.procs, vo.SyncdIdent {Group: syncGroup, Ident: syncIdent})
	pm.mu.Unlock()

	return nil
}
