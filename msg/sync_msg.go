package msg

func init() {
	messageMap[SYNC_TAGET] = map[MessageCode]MessageDesc{
		SYNC___MASTER_MANAGE_DB_SELECT_FAILED: {Code: 10001, Level: E, Name: "SYNC___MASTER_MANAGE_DB_SELECT_FAILED", Text: "manage db select failed, check db or query status"},

		SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED: {Code: 10002, Level: E, Name: "SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED", Text: "manage db select succ but fetch data failed, check db or query status"},

		SYNC___MASTER_SYNC_ROCESS_START_FAILED: {Code: 10003, Level: E, Name: "SYNC___MASTER_SYNC_ROCESS_START_FAILED", Text: "sync process start failed"},

		SYNC___SYNCD_DBFETCHER_FAILED: {Code: 10004, Level: E, Name: "SYNC___SYNCD_DBFETCHER_FAILED", Text: "syncd get failed db data"},

		SYNC___SYNCD_GET_FAILED_SELF_POOL: {Code: 12005, Level: E, Name: "SYNC___SYNCD_GET_FAILED_SELF_POOL", Text: "syncd get failed self pool"},

		SYNC___MASTER_SYNC_ROCESS_KILL_FAILED: {Code: 12004, Level: C, Name: "SYNC___MASTER_SYNC_ROCESS_KILL_FAILED", Text: "sync process kill failed"},
	}
}
