package cce

type AddOnInfo struct {
	Meta           *Meta            `json:"meta,omitempty"`
	Instance       *AddOnInstance   `json:"instance,omitempty"`
	MultiInstances []*AddOnInstance `json:"multiInstances,omitempty"`
}
