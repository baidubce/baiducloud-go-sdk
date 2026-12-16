package mongodb

type TableRestoreItem struct {
	MongodbType *string          `json:"type,omitempty"`
	Name        *string          `json:"name,omitempty"`
	NewName     *string          `json:"newName,omitempty"`
	SubObjects  []*SubObjectItem `json:"subObjects,omitempty"`
}
