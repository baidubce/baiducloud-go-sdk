package apm

type EvalResultOutput struct {
	CustomOutputs *string `json:"customOutputs,omitempty"`
	Explanation   *string `json:"explanation,omitempty"`
	Process       *string `json:"process,omitempty"`
}
