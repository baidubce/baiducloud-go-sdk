package mongodb

type SubObjectItem struct {
	MongodbType *string `json:"type,omitempty"`
	Name        *string `json:"name,omitempty"`
	NewName     *string `json:"newName,omitempty"`
}
