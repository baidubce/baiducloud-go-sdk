package mongodb

type EnableAuditLogServiceRequest struct {
	InstanceId  *string `json:"-"`
	Type        *string `json:"-"`
	MongodbType *string `json:"type,omitempty"`
}
