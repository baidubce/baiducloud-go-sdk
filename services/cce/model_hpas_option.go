package cce

type HPASOption struct {
	AppType             *string `json:"appType,omitempty"`
	AppPerformanceLevel *string `json:"appPerformanceLevel,omitempty"`
	Name                *string `json:"name,omitempty"`
	Description         *string `json:"description,omitempty"`
}
