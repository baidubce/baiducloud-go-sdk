package mongodb

type UpdateUserPermissionsRequest struct {
	InstanceId *string     `json:"-"`
	Name       *string     `json:"name,omitempty"`
	Roles      []*RoleInfo `json:"roles,omitempty"`
}
