package apm

type AgentApiInfo struct {
	Id                   *string                 `json:"id,omitempty"`
	Name                 *string                 `json:"name,omitempty"`
	Description          *string                 `json:"description,omitempty"`
	Endpoint             *string                 `json:"endpoint,omitempty"`
	NetworkType          *string                 `json:"networkType,omitempty"`
	PrivateNetwork       *AgentApiPrivateNetwork `json:"privateNetwork,omitempty"`
	Headers              []*AgentApiHeader       `json:"headers,omitempty"`
	MaxRequestsPerSecond *int64                  `json:"maxRequestsPerSecond,omitempty"`
	TimeoutMilliSeconds  *int64                  `json:"timeoutMilliSeconds,omitempty"`
	MaxRetries           *int64                  `json:"maxRetries,omitempty"`
	CreatedTimestamp     *string                 `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp     *string                 `json:"updatedTimestamp,omitempty"`
}
