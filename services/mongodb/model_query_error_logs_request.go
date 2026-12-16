package mongodb

type QueryErrorLogsRequest struct {
	InstanceId           *string `json:"-"`
	QueryErrorLogRecords *string `json:"-"`
	MemberId             *string `json:"-"`
	StartTime            *string `json:"-"`
	EndTime              *string `json:"-"`
	Limit                *int32  `json:"-"`
	Marker               *string `json:"-"`
}
