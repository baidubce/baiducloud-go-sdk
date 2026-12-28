package apm

type TraceField struct {
	Name    *string `json:"name,omitempty"`
	ApmType *string `json:"type,omitempty"`
}
