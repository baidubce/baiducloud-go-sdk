package mongodb

type QueryTheListOfRunningLogsRequest struct {
	DbInstanceId *string `json:"-"`
	MemberId     *string `json:"-"`
	Type         *string `json:"-"`
	StartTime    *string `json:"-"`
	EndTime      *string `json:"-"`
}
