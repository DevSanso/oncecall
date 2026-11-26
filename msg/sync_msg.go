package msg

func init() {
	messageMap[SYNC_TAGET] = map[MessageCode]MessageDesc{
		SYNC___MASTER_MANAGE_DB_SELECT_FAILED: {Code: 10001, Level: E, Name: "SYNC___MASTER_MANAGE_DB_SELECT_FAILED", Text: "manage db select failed, check db or query status"},

		SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED: {Code: 10002, Level: E, Name: "SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED", Text: "manage db select succ but fetch data failed, check db or query status"},
	}
}
