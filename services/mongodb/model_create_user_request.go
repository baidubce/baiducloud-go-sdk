package mongodb

type CreateUserRequest struct {
	InstanceId  *string     `json:"-"`
	Name        *string     `json:"name,omitempty"`
	Password    *string     `json:"password,omitempty"`
	Description *string     `json:"description,omitempty"`
	Roles       []*RoleInfo `json:"roles,omitempty"`
}
