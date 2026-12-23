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
			Address string `json:"address"`
		} `json:"standard"`
	} `toml:"perf"`

	Log struct {
		Level string `toml:"level"`
		Type  string `toml:"type"`

		File *struct {
			Dir     string `toml:"dir"`
			MaxSize string `toml:"max_size"`
			Rotate  int    `toml:"rotate"`
		} `toml:"file"`

		Conn *struct {
			ConnInfo      ConnConfig `toml:"conn_info"`
			InsertCmd     string     `toml:"insert_cmd"`
			PollingTimeMs int        `toml:"polling_time_ms"`
		} `toml:"conn"`
	} `toml:"log"`

	Cmd struct {
		Db struct {
			Query struct {
				Manage struct {
					DbSyncList string `toml:"db_sync_list"`
				} `toml:"manage"`
				Sync struct {
					SelfConnInfo string `toml:"self_conn_info"`
					ConnList     string `toml:"conn_list"`
					ConnOption   string `toml:"conn_option"`
					Plan         string `toml:"plan"`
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

		Perf: struct {
			Standard *struct {
				Address string `json:"address"`
			} `json:"standard"`
		}{
			Standard: &struct {
				Address string `json:"address"`
			}{
				Address: "localhost:8001",
			},
		},
		Log: struct {
			Level string `toml:"level"`
			Type  string `toml:"type"`

			File *struct {
				Dir     string `toml:"dir"`
				MaxSize string `toml:"max_size"`
				Rotate  int    `toml:"rotate"`
			} `toml:"file"`

			Conn *struct {
				ConnInfo      ConnConfig `toml:"conn_info"`
				InsertCmd     string     `toml:"insert_cmd"`
				PollingTimeMs int        `toml:"polling_time_ms"`
			} `toml:"conn"`
		}{
			Level: "debug",
			Type:  "file",

			File: &struct {
				Dir     string `toml:"dir"`
				MaxSize string `toml:"max_size"`
				Rotate  int    `toml:"rotate"`
			}{
				Dir:     "../log",
				MaxSize: "100M",
				Rotate:  3,
			},
			Conn: &struct {
				ConnInfo      ConnConfig `toml:"conn_info"`
				InsertCmd     string     `toml:"insert_cmd"`
				PollingTimeMs int        `toml:"polling_time_ms"`
			}{
				ConnInfo: ConnConfig{
					Name:     "log",
					Id:       "cassandra",
					Password: "cassandra",
					Server:   "localhost:9042",
					DBType:   "cassandra",
					MaxConn:  5,
				},
				InsertCmd: `INSERT INTO log_data (log_time, system_name, group_name, 
                      ident_name, log_level, message, fn_name, file, line) values(?,?,?,?,?,?,?,?,?) USING TTL 864000 `,
				PollingTimeMs: 100,
			},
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
						ConnOption   string `toml:"conn_option"`
						Plan         string `toml:"plan"`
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
						ConnOption   string `toml:"conn_option"`
						Plan         string `toml:"plan"`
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
						ConnOption   string `toml:"conn_option"`
						Plan         string `toml:"plan"`
					} `toml:"sync"`
				}{
					Manage: struct {
						DbSyncList string `toml:"db_sync_list"`
					}{DbSyncList: "SELECT db_uuid, db_group FROM sync_conn where is_enable = true and system = $1 "},
					Sync: struct {
						SelfConnInfo string `toml:"self_conn_info"`
						ConnList     string `toml:"conn_list"`
						ConnOption   string `toml:"conn_option"`
						Plan         string `toml:"plan"`
					}{
						SelfConnInfo: `SELECT * FROM conn_list where system = $1 and group = $2 and db_uuid = $3 and is_enable = true`,
						ConnList:     "SELECT * FROM conn_list where system = $1 and is_enable = true",
						ConnOption:   `SELECT opt.db_uuid, opt."key", opt.value FROM db_option opt where system = $1 and group = $2 and db_uuid = $3`,
						Plan:         `SELECT hashtextextended(s.script_data, 0)::BIGINT ,s.script_name, s.script_data, s.p_type from scripts s where system = $1  and is_enable = true `,
					},
				},
			},
		},
	}
)
