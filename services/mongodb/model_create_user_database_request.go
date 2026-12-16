package mongodb

type CreateUserDatabaseRequest struct {
	InstanceId     *string `json:"-"`
	Name           *string `json:"-"`
	CollectionName *string `json:"collectionName,omitempty"`
	Description    *string `json:"description,omitempty"`
}
