package bls

type DebugDSLResult struct {
	Total   *int32         `json:"total,omitempty"`
	Outputs []*DebugOutput `json:"outputs,omitempty"`
}
