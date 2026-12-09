package vo

import "oncecall/connpool/types"

type SyncdConnInfo struct {
	Group string
	Ident string
	Info types.ConnConfig
}

type SyncdScriptData struct {
	Hash int64
	Name string
	Data string
}