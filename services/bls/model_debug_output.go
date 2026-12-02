package bls

type DebugOutput struct {
	Input    *string `json:"input,omitempty"`
	Output   *string `json:"output,omitempty"`
	Dropped  *bool   `json:"dropped,omitempty"`
	BlsError *string `json:"error,omitempty"`
}
