package agentworks

type CreateModelServiceRequest struct {
	Source            *string `json:"source,omitempty"`
	ModelName         *string `json:"modelName,omitempty"`
	DownstreamModelId *string `json:"downstreamModelId,omitempty"`
	BaseURL           *string `json:"baseURL,omitempty"`
	ApiKey            *string `json:"apiKey,omitempty"`
	ContextWindow     *int32  `json:"contextWindow,omitempty"`
	MaxOutput         *int32  `json:"maxOutput,omitempty"`
}
