package rds

type MinorVersionPreCheckRequest struct {
	LeaderId   *string `json:"leaderId,omitempty"`
	FollowerId *string `json:"followerId,omitempty"`
}
