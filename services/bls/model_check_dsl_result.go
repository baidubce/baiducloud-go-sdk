package bls

type CheckDSLResult struct {
	Valid   *bool   `json:"valid,omitempty"`
	Message *string `json:"message,omitempty"`
}
