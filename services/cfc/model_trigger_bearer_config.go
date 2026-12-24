package cfc

type TriggerBearerConfig struct {
	Tokens        []*TriggerBearerToken `json:"tokens,omitempty"`
	PathMatchMode *string               `json:"pathMatchMode,omitempty"`
	PathPatterns  []*string             `json:"pathPatterns,omitempty"`
}
