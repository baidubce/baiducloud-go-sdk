package rds

type HotActiveInstanceGroupStrongCuttingRequest struct {
	GroupId   *string `json:"-"`
	LeaderId  *string `json:"leaderId,omitempty"`
	Force     *int32  `json:"force,omitempty"`
	MaxBehind *int32  `json:"maxBehind,omitempty"`
}
