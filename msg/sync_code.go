package msg

const SYNC_TAGET MessageTarget = 1
const (
	SYNC___MASTER_MANAGE_DB_SELECT_FAILED            MessageCode = 10001
	SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED MessageCode = 10002
	SYNC___MASTER_SYNC_ROCESS_START_FAILED           MessageCode = 10003
	SYNC___SYNCD_DBFETCHER_FAILED                    MessageCode = 10004
	SYNC___SYNCD_GET_FAILED_SELF_POOL                MessageCode = 12005
	SYNC___MASTER_SYNC_ROCESS_KILL_FAILED            MessageCode = 12004
)
