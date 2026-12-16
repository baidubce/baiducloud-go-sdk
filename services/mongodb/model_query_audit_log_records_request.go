package mongodb

type QueryAuditLogRecordsRequest struct {
	InstanceId *string `json:"-"`
	StartTime  *string `json:"-"`
	EndTime    *string `json:"-"`
	Limit      *string `json:"-"`
	OpType     *string `json:"-"`
	Database   *string `json:"-"`
	Collection *string `json:"-"`
	User       *string `json:"-"`
	RemoteIp   *string `json:"-"`
}
