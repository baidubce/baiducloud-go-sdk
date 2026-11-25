package rds

type GroupInfo struct {
	GroupId   *string        `json:"groupId,omitempty"`
	Name      *string        `json:"name,omitempty"`
	Count     *int32         `json:"count,omitempty"`
	Leader    *GroupMember   `json:"leader,omitempty"`
	Followers []*GroupMember `json:"followers,omitempty"`
}
