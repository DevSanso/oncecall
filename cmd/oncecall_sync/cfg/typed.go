package cfg

import (
	"oncecall/connpool/types"
)

type ConnConfig = types.ConnConfig

type BindQueryPlan struct {
	Bind *struct {
		Vm *struct {
			Lang   string `toml:"lang"`
			Script string `toml:"script"`
		} `toml:"vm"`

		Prev bool `toml:"prev"`

		SQL *struct {
			Query         string `toml:"query"`
			IsTransaction bool   `toml:"is_tran"`
		} `toml:"sql"`
	} `toml:"bind"`

	Tran  bool   `toml:"is_tran"`
	Query string `toml:"query"`

	IsNext *struct {
		Query string `toml:"query"`
	} `toml:"is_next"`
}

type FetchGroupPlanRoot struct {
	Interval struct {
		Sec int `toml:"sec"`
	} `toml:"interval"`

	IsSerial bool   `toml:"is_serial"`
	Group    string `toml:"group"`

	Filter *struct {
		Query     string  `toml:"query"`
		IsManager bool    `toml:"is_manager"`
		Ident     *string `toml:"ident"`
	} `toml:"filter"`

	Init *struct {
		Self []struct {
			Query        string `toml:"query"`
			TriggerQuery string `toml:"trigger"`
		} `toml:"self"`

		Read []struct {
			Query        string `toml:"query"`
			TriggerQuery string `toml:"trigger"`
		} `toml:"read"`
	} `toml:"init"`

	Plans struct {
		Read struct {
			Query string `toml:"query"`
		}

		Self struct {
			CommitCount   *int   `toml:"commit_count"`
			Query         string `toml:"query"`
			IsTransaction bool   `toml:"is_tran"`
		}
	} `toml:"plan"`
}

type SimplePlanRoot struct {
	Interval struct {
		Sec int `toml:"sec"`
	} `toml:"interval"`

	Init *struct {
		Self []struct {
			Query        string `toml:"query"`
			TriggerQuery string `toml:"trigger"`
		} `toml:"self"`

		Read map[int]struct {
			Query        []string `toml:"query"`
			TriggerQuery string   `toml:"trigger"`
		} `toml:"read"`
	} `toml:"init"`

	Plans struct {
		Read []struct {
			ReadGroup string        `toml:"group"`
			ReadIdent string        `toml:"identifier"`
			ReadPlan  BindQueryPlan `toml:"read_plan"`
		} `toml:"read"`
		Sync BindQueryPlan `toml:"sync"`
	} `toml:"plan"`
}

type GroupPlanRoot struct {
	Interval struct {
		Sec int `toml:"sec"`
	} `toml:"interval"`

	IsSerial bool   `toml:"is_serial"`
	Group    string `toml:"group"`

	Filter *struct {
		Query     string  `toml:"query"`
		IsManager bool    `toml:"is_manager"`
		Ident     *string `toml:"ident"`
	} `toml:"filter"`

	Init *struct {
		Self []struct {
			Query        string `toml:"query"`
			TriggerQuery string `toml:"trigger"`
		} `toml:"self"`

		Group []struct {
			Query        string `toml:"query"`
			TriggerQuery string `toml:"trigger"`
		} `toml:"group"`
	} `toml:"init"`

	Plans struct {
		Read []struct {
			ReadPlan BindQueryPlan `toml:"read_plan"`
		} `toml:"read"`
		Sync BindQueryPlan `toml:"sync"`
	} `toml:"plan"`
}

type PlanConfig struct {
	Type       string              `toml:"p_type"`
	Simple     *SimplePlanRoot     `toml:"simple"`
	Group      *GroupPlanRoot      `toml:"group"`
	FetchGroup *FetchGroupPlanRoot `toml:"fetch_group"`
}

type ProcessConfig struct {
	Version  int `toml:"version"`
	ManageDB struct {
		Ping     string     `toml:"ping"`
		ConnInfo ConnConfig `toml:"conn_info"`
	} `toml:"manage"`

	Perf struct {
		Standard *struct {
			Address string
		}
	}

	Log struct {
		Level string

		File *struct {
			Dir     string
			MaxSize string
			Rotate  int
		}
	}

	Exec struct {
		LoopIntervalSec int
		UpdateTimeoutMs int
		FetchTimeoutMs  int
	}

	Cmd struct {
		Db struct {
			Query struct {
				Manage struct {
					DbSyncList string `toml:"db_sync_list"`
				} `toml:"manage"`
				Sync struct {
					SelfConnInfo string `toml:"self_conn_info"`
					ConnList     string `toml:"conn_list"`
					DbOption     string `toml:"db_option"`
					Script       string `toml:"script"`
				} `toml:"sync"`
			} `toml:"query"`
		} `toml:"db"`
	} `toml:"cmd"`
}

var (
	DefaultProcessConfig = ProcessConfig{
		Version: 1,
		ManageDB: struct {
			Ping     string     `toml:"ping"`
			ConnInfo ConnConfig `toml:"conn_info"`
		}{
			Ping: "SELECT 1",
			ConnInfo: ConnConfig{
				Name:     "postgres",
				Id:       "postgres",
				Password: "postgres",
				Server:   "localhost:5432",
				DBType:   "postgres",
				MaxConn:  5,
			},
		},

		Perf: struct{ Standard *struct{ Address string } }{
			Standard: &struct{ Address string }{
				Address: "localhost:8001",
			},
		},
		Log: struct {
			Level string
			File  *struct {
				Dir     string
				MaxSize string
				Rotate  int
			}
		}{
			Level: "debug",
			File: &struct {
				Dir     string
				MaxSize string
				Rotate  int
			}{
				Dir:     "../log",
				MaxSize: "100M",
				Rotate:  3,
			},
		},
		Exec: struct {
			LoopIntervalSec int
			UpdateTimeoutMs int
			FetchTimeoutMs  int
		}{
			LoopIntervalSec: 5,
			UpdateTimeoutMs: 1000,
			FetchTimeoutMs:  1000,
		},

		Cmd: struct {
			Db struct {
				Query struct {
					Manage struct {
						DbSyncList string `toml:"db_sync_list"`
					} `toml:"manage"`
					Sync struct {
						SelfConnInfo string `toml:"self_conn_info"`
						ConnList     string `toml:"conn_list"`
						DbOption     string `toml:"db_option"`
						Script       string `toml:"script"`
					} `toml:"sync"`
				} `toml:"query"`
			} "toml:\"db\""
		}{
			Db: struct {
				Query struct {
					Manage struct {
						DbSyncList string `toml:"db_sync_list"`
					} `toml:"manage"`
					Sync struct {
						SelfConnInfo string `toml:"self_conn_info"`
						ConnList     string `toml:"conn_list"`
						DbOption     string `toml:"db_option"`
						Script       string `toml:"script"`
					} `toml:"sync"`
				} `toml:"query"`
			}{
				struct {
					Manage struct {
						DbSyncList string `toml:"db_sync_list"`
					} `toml:"manage"`
					Sync struct {
						SelfConnInfo string `toml:"self_conn_info"`
						ConnList     string `toml:"conn_list"`
						DbOption     string `toml:"db_option"`
						Script       string `toml:"script"`
					} `toml:"sync"`
				}{
					Manage: struct {
						DbSyncList string `toml:"db_sync_list"`
					}{DbSyncList: "SELECT db_uuid, db_group FROM sync_conn where is_enable = true and system = $1 "},
					Sync: struct {
						SelfConnInfo string `toml:"self_conn_info"`
						ConnList     string `toml:"conn_list"`
						DbOption     string `toml:"db_option"`
						Script       string `toml:"script"`
					}{
						SelfConnInfo: "SELECT * FROM conn_list where system = $1 and group = $2 and db_uuid = $3 and is_enable = true",
						ConnList:     "SELECT * FROM conn_list where system = $1 and is_enable = true",
						DbOption:     `SELECT opt.db_uuid, opt."key", opt.value FROM db_option opt where system = $1 and group = $1 and db_uuid = $2`,
						Script:       `SELECT hashtextextended(s.script_data, 0)::BIGINT ,s.script_name, s.script_data, s.p_type from scripts s where system = $1  and is_enable = true `,
					},
				},
			},
		},
	}
)
