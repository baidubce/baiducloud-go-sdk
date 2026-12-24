package cfc

type CreateEventSourceMappingRequest struct {
	FunctionName              *string `json:"FunctionName,omitempty"`
	EventSourceBrn            *string `json:"EventSourceBrn,omitempty"`
	StartingPosition          *string `json:"StartingPosition,omitempty"`
	BatchSize                 *int32  `json:"BatchSize,omitempty"`
	Enabled                   *bool   `json:"Enabled,omitempty"`
	CfcType                   *string `json:"Type,omitempty"`
	StartingPositionTimestamp *string `json:"StartingPositionTimestamp,omitempty"`
	ClusterID                 *string `json:"clusterID,omitempty"`
	ConsumerGroupId           *string `json:"ConsumerGroupId,omitempty"`
	UserName                  *string `json:"UserName,omitempty"`
	Password                  *string `json:"Password,omitempty"`
	MetaHostEndpoint          *string `json:"MetaHostEndpoint,omitempty"`
	MetaHostPort              *int32  `json:"MetaHostPort,omitempty"`
	ClusterName               *string `json:"ClusterName,omitempty"`
	PipeName                  *string `json:"PipeName,omitempty"`
	PipeletNum                *int32  `json:"PipeletNum,omitempty"`
	StartPoint                *int64  `json:"StartPoint,omitempty"`
	ACLName                   *string `json:"ACLName,omitempty"`
	ACLPassword               *string `json:"ACLPassword,omitempty"`
}
