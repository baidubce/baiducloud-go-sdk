package cfc

type RelationConfiguration struct {
	Resource *string `json:"Resource,omitempty"`
	Status   *string `json:"Status,omitempty"`
	// EventType is a string for CDN triggers and a string array for BOS triggers.
	EventType          interface{} `json:"EventType,omitempty"`
	Name               *string     `json:"Name,omitempty"`
	ResourcePath       *string     `json:"ResourcePath,omitempty"`
	Method             *string     `json:"Method,omitempty"`
	AuthType           *string     `json:"AuthType,omitempty"`
	Domains            []*string   `json:"Domains,omitempty"`
	Remark             *string     `json:"Remark,omitempty"`
	Brn                *string     `json:"Brn,omitempty"`
	EndpointPrefix     *string     `json:"EndpointPrefix,omitempty"`
	Prefix             *string     `json:"Prefix,omitempty"`
	Suffix             *string     `json:"Suffix,omitempty"`
	Enabled            *string     `json:"Enabled,omitempty"`
	Input              *string     `json:"Input,omitempty"`
	ScheduleExpression *string     `json:"ScheduleExpression,omitempty"`
	// API Gateway trigger configuration.
	ApiID       *string     `json:"ApiID,omitempty"`
	ApiName     *string     `json:"ApiName,omitempty"`
	AuthConfig  *string     `json:"AuthConfig,omitempty"`
	Description *string     `json:"Description,omitempty"`
	FunctionBrn *string     `json:"FunctionBrn,omitempty"`
	GroupID     *string     `json:"GroupID,omitempty"`
	GroupId     *string     `json:"GroupId,omitempty"`
	GroupName   *string     `json:"GroupName,omitempty"`
	DeployStage *string     `json:"DeployStage,omitempty"`
	Protocol    *string     `json:"Protocol,omitempty"`
	StageTag    interface{} `json:"StageTag,omitempty"`
	// AI Gateway trigger configuration.
	AccessPath     *string `json:"AccessPath,omitempty"`
	InstanceId     *string `json:"InstanceId,omitempty"`
	McpServiceName *string `json:"McpServiceName,omitempty"`
	UpstreamPath   *string `json:"UpstreamPath,omitempty"`
	// BLS trigger configuration.
	LogStreamName   *string `json:"LogStreamName,omitempty"`
	Logrecord       *string `json:"Logrecord,omitempty"`
	TriggerInterval *string `json:"TriggerInterval,omitempty"`
}
