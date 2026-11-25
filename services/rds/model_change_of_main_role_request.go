package rds

type ChangeOfMainRoleRequest struct {
	GroupId  *string `json:"-"`
	LeaderId *string `json:"leaderId,omitempty"`
}
