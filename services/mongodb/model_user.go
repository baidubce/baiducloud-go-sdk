package mongodb

type User struct {
	Name        *string     `json:"name,omitempty"`
	Description *string     `json:"description,omitempty"`
	Roles       []*RoleInfo `json:"roles,omitempty"`
}
