package agentworks

type CheckModelConnectivityRequest struct {
	ServiceId *string `json:"serviceId,omitempty"`
	BaseURL   *string `json:"baseURL,omitempty"`
	ApiKey    *string `json:"apiKey,omitempty"`
}
