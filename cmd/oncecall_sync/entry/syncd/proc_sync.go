package syncd

type ProcSync interface {
	IsParentRunning() bool
}

type implProcSync struct{}

func NewProcSync() ProcSync {
	return &implProcSync{}
}