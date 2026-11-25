package rds

type InstanceStartupRequest struct {
	InstanceIds []*string `json:"instanceIds,omitempty"`
}
