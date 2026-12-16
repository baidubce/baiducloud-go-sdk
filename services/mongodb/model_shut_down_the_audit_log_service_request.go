package mongodb

type ShutDownTheAuditLogServiceRequest struct {
	InstanceId   *string `json:"-"`
	Type         *string `json:"-"`
	DbInstanceId *string `json:"dbInstanceId,omitempty"`
	MongodbType  *string `json:"type,omitempty"`
}
