package mongodb

type OpenOperationLogRequest struct {
	DbInstanceId *string `json:"-"`
	MongodbType  *string `json:"type,omitempty"`
}
