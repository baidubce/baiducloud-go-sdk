package agentworks

type UpdateModelServiceRequest struct {
	ServiceId         *string `json:"serviceId,omitempty"`
	DownstreamModelId *string `json:"downstreamModelId,omitempty"`
	BaseURL           *string `json:"baseURL,omitempty"`
	ApiKey            *string `json:"apiKey,omitempty"`
	ContextWindow     *int32  `json:"contextWindow,omitempty"`
	MaxOutput         *int32  `json:"maxOutput,omitempty"`
}
