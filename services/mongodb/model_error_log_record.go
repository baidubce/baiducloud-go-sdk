package mongodb

type ErrorLogRecord struct {
	OperationTime *string `json:"operationTime,omitempty"`
	Category      *string `json:"category,omitempty"`
	Content       *string `json:"content,omitempty"`
	ConnInfo      *string `json:"connInfo,omitempty"`
}
