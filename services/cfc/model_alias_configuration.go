package cfc

type AliasConfiguration struct {
	AliasBrn                *string  `json:"AliasBrn,omitempty"`
	AliasArn                *string  `json:"AliasArn,omitempty"`
	FunctionName            *string  `json:"FunctionName,omitempty"`
	FunctionVersion         *string  `json:"FunctionVersion,omitempty"`
	Name                    *string  `json:"Name,omitempty"`
	Description             *string  `json:"Description,omitempty"`
	Uid                     *string  `json:"Uid,omitempty"`
	UpdatedAt               *string  `json:"UpdatedAt,omitempty"`
	CreatedAt               *string  `json:"CreatedAt,omitempty"`
	AdditionalVersion       *string  `json:"AdditionalVersion,omitempty"`
	AdditionalVersionWeight *float64 `json:"AdditionalVersionWeight,omitempty"`
}
