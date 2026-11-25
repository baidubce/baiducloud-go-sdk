package rds

type CreateInstanceGroupRequest struct {
	Name     *string `json:"name,omitempty"`
	LeaderId *string `json:"leaderId,omitempty"`
}
