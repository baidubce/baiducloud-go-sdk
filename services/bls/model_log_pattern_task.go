package bls

type LogPatternTask struct {
	Id            *string   `json:"id,omitempty"`
	Project       *string   `json:"project,omitempty"`
	LogstoreName  *string   `json:"logstoreName,omitempty"`
	LogStreamName *string   `json:"logStreamName,omitempty"`
	Query         *string   `json:"query,omitempty"`
	SourceFields  []*string `json:"sourceFields,omitempty"`
	AggFields     []*string `json:"aggFields,omitempty"`
	TrainRows     *int64    `json:"trainRows,omitempty"`
	Status        *int32    `json:"status,omitempty"`
	ErrorCode     *string   `json:"errorCode,omitempty"`
	ErrorMsg      *string   `json:"errorMsg,omitempty"`
	StartTime     *int64    `json:"startTime,omitempty"`
	EndTime       *int64    `json:"endTime,omitempty"`
	CreateTime    *int64    `json:"createTime,omitempty"`
	UpdateTime    *int64    `json:"updateTime,omitempty"`
	From          *string   `json:"from,omitempty"`
	To            *string   `json:"to,omitempty"`
}
