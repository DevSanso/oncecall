package msg

func init() {
	messageMap[SYNC_TAGET] = map[MessageCode]MessageDesc{
		SYNC___MASTER_MANAGE_DB_SELECT_FAILED: {Code: 10001, Level: E, Name: "SYNC___MASTER_MANAGE_DB_SELECT_FAILED", Text: "manage db select failed, check db or query status"},

		SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED: {Code: 10002, Level: E, Name: "SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED", Text: "manage db select succ but fetch data failed, check db or query status"},

		SYNC___MASTER_SYNC_PROCESS_START_FAILED: {Code: 10003, Level: E, Name: "SYNC___MASTER_SYNC_PROCESS_START_FAILED", Text: "sync process start failed"},

		SYNC___SYNCD_DBFETCHER_FAILED: {Code: 10004, Level: E, Name: "SYNC___SYNCD_DBFETCHER_FAILED", Text: "syncd get failed db data"},

		SYNC___SYNCD_GET_FAILED_SELF_POOL: {Code: 10005, Level: E, Name: "SYNC___SYNCD_GET_FAILED_SELF_POOL", Text: "syncd get failed self pool"},

		SYNC___SYNCD_CREATE_FAILED_POOL: {Code: 10006, Level: E, Name: "SYNC___SYNCD_CREATE_FAILED_POOL", Text: "syncd create conn pool failed"},

		SYNC___SYNCD_DELETE_FAILED_POOL: {Code: 10007, Level: E, Name: "SYNC___SYNCD_DELETE_FAILED_POOL", Text: "syncd delete conn pool failed"},

		SYNC___SYNCD_FAILED_PLAN_RUN: {Code: 10008, Level: E, Name: "SYNC___SYNCD_FAILED_PLAN_RUN", Text: "syncd plan run failed"},

		SYNC___MASTER_SYNC_ROCESS_KILL_FAILED: {Code: 12004, Level: C, Name: "SYNC___MASTER_SYNC_ROCESS_KILL_FAILED", Text: "sync process kill failed"},

		SYNC___SYNCD_MASTER_PROCESS_DOWN: {Code: 12005, Level: C, Name: "SYNC___SYNCD_MASTER_PROCESS_DOWN", Text: "master process down"},

		SYNC___SYNCD_SELFCONN_LOAD_FAILED: {Code: 12006, Level: C, Name: "SYNC___SYNCD_SELFCONN_LOAD_FAILED", Text: "syncd conn get failed"},

		SYNC___SYNCD_LOAD_FAILED_NEW_CONN: {Code: 14001, Level: W, Name: "SYNC___SYNCD_LOAD_FAILED_NEW_CONN", Text: "the connection failed, but it only logs a warning instead of throwing an error."},

		SYNC___SYNCD_LOAD_FAILED_NEW_PLAN: {Code: 14002, Level: W, Name: "SYNC___SYNCD_LOAD_FAILED_NEW_PLAN", Text: "the plan failed, but it only logs a warning instead of throwing an error."},
	}
}
