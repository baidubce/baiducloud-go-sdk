package rds

type BatchJoinTheHotActiveInstanceGroupRequest struct {
	LeaderId    *string   `json:"leaderId,omitempty"`
	FollowerIds []*string `json:"followerIds,omitempty"`
	Name        *string   `json:"name,omitempty"`
}
