package mongodb

type DeleteUserDatabaseRequest struct {
	InstanceId *string `json:"-"`
	Name       *string `json:"name,omitempty"`
}
