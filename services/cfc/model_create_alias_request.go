package cfc

type CreateAliasRequest struct {
	FunctionName             *string             `json:"-"`
	Name                     *string             `json:"Name,omitempty"`
	FunctionVersion          *string             `json:"FunctionVersion,omitempty"`
	Description              *string             `json:"Description,omitempty"`
	AdditionalVersionWeights *map[string]float64 `json:"AdditionalVersionWeights,omitempty"`
}
