package state

import (
	"oncecall/utils/generic"
)

type ThreadKey generic.Pair[string, string]

func NewIdentKey(poolDB, scriptName string) ThreadKey {
	return ThreadKey{poolDB, scriptName}
}

func (k *ThreadKey) PoolID() string {
	return k.First
}

func (k *ThreadKey) ScriptName() string {
	return k.Second
}
