package mongodb

type LogServiceModel struct {
	MongodbType *string `json:"type,omitempty"`
	Status      *string `json:"status,omitempty"`
}
