package mongodb

type DeleteUserRequest struct {
	InstanceId *string `json:"-"`
	Name       *string `json:"name,omitempty"`
}
