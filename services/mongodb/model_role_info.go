package mongodb

type RoleInfo struct {
	DbName *string `json:"dbName,omitempty"`
	Role   *string `json:"role,omitempty"`
}
