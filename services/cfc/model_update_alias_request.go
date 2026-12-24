package cfc

type UpdateAliasRequest struct {
	FunctionName             *string             `json:"-"`
	AliasName                *string             `json:"-"`
	FunctionVersion          *string             `json:"FunctionVersion,omitempty"`
	Description              *string             `json:"Description,omitempty"`
	AdditionalVersionWeights *map[string]float64 `json:"AdditionalVersionWeights,omitempty"`
}
