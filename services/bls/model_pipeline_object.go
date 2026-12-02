package bls

type PipelineObject struct {
	Project      *string `json:"project,omitempty"`
	LogStoreName *string `json:"logStoreName,omitempty"`
	StartTime    *string `json:"startTime,omitempty"`
	Alias        *string `json:"alias,omitempty"`
	Region       *string `json:"region,omitempty"`
	UserId       *string `json:"userId,omitempty"`
	Ak           *string `json:"ak,omitempty"`
	Sk           *string `json:"sk,omitempty"`
	RoleName     *string `json:"roleName,omitempty"`
}
