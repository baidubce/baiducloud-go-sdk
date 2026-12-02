package bls

type InstanceStatusResponseV3 struct {
	InstanceID              *string `json:"instanceID,omitempty"`
	InstanceName            *string `json:"instanceName,omitempty"`
	Ip                      *string `json:"ip,omitempty"`
	Status                  *string `json:"status,omitempty"`
	AgentVersion            *string `json:"agentVersion,omitempty"`
	CreationDateTime        *string `json:"creationDateTime,omitempty"`
	UpdatedTime             *string `json:"updatedTime,omitempty"`
	IsAvailableForNewConfig *bool   `json:"isAvailableForNewConfig,omitempty"`
	Groups                  *string `json:"groups,omitempty"`
	Tags                    []*Tag  `json:"tags,omitempty"`
	BytesWritten            *int64  `json:"bytesWritten,omitempty"`
	Errors                  *string `json:"errors,omitempty"`
}
