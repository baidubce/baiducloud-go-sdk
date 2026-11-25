package rds

type JoinAnInstanceGroupRequest struct {
	GroupId    *string `json:"-"`
	FollowerId *string `json:"followerId,omitempty"`
}
