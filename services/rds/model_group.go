package rds

type Group struct {
	GroupId   *string     `json:"groupId,omitempty"`
	Name      *string     `json:"name,omitempty"`
	Count     *int32      `json:"count,omitempty"`
	Leader    *Instance   `json:"leader,omitempty"`
	Followers []*Instance `json:"followers,omitempty"`
}
