package agentworks

type Limits struct {
	MaxLifetime *string `json:"maxLifetime,omitempty"`
	IdleTimeout *string `json:"idleTimeout,omitempty"`
	MaxTurns    *int32  `json:"maxTurns,omitempty"`
}
