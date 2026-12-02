package bls

type PipelineSrc struct {
	Project      *string `json:"project,omitempty"`
	LogStoreName *string `json:"logStoreName,omitempty"`
	StartTime    *string `json:"startTime,omitempty"`
	EndTime      *string `json:"endTime,omitempty"`
	Alias        *string `json:"alias,omitempty"`
	Region       *string `json:"region,omitempty"`
}
