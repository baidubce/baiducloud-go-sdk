package agentworks

type ModelItem struct {
	ModelId              *string `json:"modelId,omitempty"`
	ModelName            *string `json:"modelName,omitempty"`
	DisplayName          *string `json:"displayName,omitempty"`
	Source               *string `json:"source,omitempty"`
	Address              *string `json:"address,omitempty"`
	ContextWindow        *string `json:"contextWindow,omitempty"`
	MaxOutput            *string `json:"maxOutput,omitempty"`
	Connectivity         *string `json:"connectivity,omitempty"`
	KeyHint              *string `json:"keyHint,omitempty"`
	ReferencedAgentCount *int64  `json:"referencedAgentCount,omitempty"`
	Editable             *bool   `json:"editable,omitempty"`
	IsDefault            *bool   `json:"isDefault,omitempty"`
	ServiceId            *string `json:"serviceId,omitempty"`
	DownstreamModelId    *string `json:"downstreamModelId,omitempty"`
	ContextWindowValue   *int32  `json:"contextWindowValue,omitempty"`
	MaxOutputValue       *int32  `json:"maxOutputValue,omitempty"`
	UpdateTime           *string `json:"updateTime,omitempty"`
}
