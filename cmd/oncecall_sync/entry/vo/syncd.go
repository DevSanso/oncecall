package vo

import "oncecall/connpool/types"

type SyncdConnInfo struct {
	Group string
	Ident string
	Info types.ConnConfig
}

type SyncdPlanData struct {
	Hash int64
	Name string
	Type string
	Data string
}