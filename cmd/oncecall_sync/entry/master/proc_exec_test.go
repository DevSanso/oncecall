package master

import (
	"crypto/md5"
	"fmt"
	"oncecall/cmd/oncecall_sync/entry/vo"
	"os"
	"path/filepath"
	"sync"
)

func testCreateTmpFile(script string, ext string) (file string, deferFn func()) {
	name := md5.Sum([]byte(script))
	tmpDir := os.TempDir()
	scriptPath := filepath.Join(tmpDir, fmt.Sprintf("%x", name)+ext)

	if err := os.WriteFile(scriptPath, []byte(script), 0600); err != nil {
		panic(err)
	}

	return scriptPath, func() {
		os.Remove(scriptPath)
	}
}

func testNewProcManager(exec string, args ...string) ProcManager {

	return &implProcManager{
		procs:       make(map[vo.SyncdIdent]managedProcess, 10),
		rootFlagStr: args,
		rootPid:     os.Getpid(),
		mu:          sync.RWMutex{},
		execution:   exec,
	}
}
