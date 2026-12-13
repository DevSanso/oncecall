package msg

const SYNC_TAGET MessageTarget = 1
const (
	SYNC___MASTER_MANAGE_DB_SELECT_FAILED            MessageCode = 10001
	SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED MessageCode = 10002
	SYNC___MASTER_SYNC_PROCESS_START_FAILED          MessageCode = 10003
	SYNC___SYNCD_DBFETCHER_FAILED                    MessageCode = 10004
	SYNC___SYNCD_GET_FAILED_SELF_POOL                MessageCode = 10005
	SYNC___SYNCD_CREATE_FAILED_POOL                  MessageCode = 10006
	SYNC___SYNCD_DELETE_FAILED_POOL                  MessageCode = 10007
	SYNC___SYNCD_FAILED_PLAN_RUN                     MessageCode = 10008
	SYNC___MASTER_SYNC_ROCESS_KILL_FAILED            MessageCode = 12004
	SYNC___SYNCD_MASTER_PROCESS_DOWN                 MessageCode = 12005
	SYNC___SYNCD_SELFCONN_LOAD_FAILED                MessageCode = 12006
	SYNC___SYNCD_LOAD_FAILED_NEW_CONN                MessageCode = 14001
	SYNC___SYNCD_LOAD_FAILED_NEW_PLAN                MessageCode = 14002
)
