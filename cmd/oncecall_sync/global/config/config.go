package config

import "oncecall/cmd/oncecall_sync/cfg"

var (
	Config    = cfg.DefaultProcessConfig
	SyncIdent string
	SyncGroup string
	SyncSystem string
)
