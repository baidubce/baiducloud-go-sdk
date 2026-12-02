package bls

type PipelineDest struct {
	Alias        *string `json:"alias,omitempty"`
	Project      *string `json:"project,omitempty"`
	LogStoreName *string `json:"logStoreName,omitempty"`
	Region       *string `json:"region,omitempty"`
	UserId       *string `json:"userId,omitempty"`
	Ak           *string `json:"ak,omitempty"`
	Sk           *string `json:"sk,omitempty"`
	RoleName     *string `json:"roleName,omitempty"`
	StartTime    *string `json:"startTime,omitempty"`
	EndTime      *string `json:"endTime,omitempty"`
}
