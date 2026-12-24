package cfc

type UpdateEventSourceMappingRequest struct {
	UUID             *string `json:"-"`
	BatchSize        *int32  `json:"BatchSize,omitempty"`
	Enabled          *bool   `json:"Enabled,omitempty"`
	FunctionName     *string `json:"FunctionName,omitempty"`
	EventSourceBrn   *string `json:"EventSourceBrn,omitempty"`
	CfcType          *string `json:"Type,omitempty"`
	MetaHostEndpoint *string `json:"MetaHostEndpoint,omitempty"`
	MetaHostPort     *int32  `json:"MetaHostPort,omitempty"`
	ClusterName      *string `json:"ClusterName,omitempty"`
	PipeName         *string `json:"PipeName,omitempty"`
	PipeletNum       *int32  `json:"PipeletNum,omitempty"`
	StartPoint       *int64  `json:"StartPoint,omitempty"`
	ACLName          *string `json:"ACLName,omitempty"`
	ACLPassword      *string `json:"ACLPassword,omitempty"`
}
