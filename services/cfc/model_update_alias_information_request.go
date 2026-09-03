package cfc

type UpdateAliasInformationRequest struct {
	FunctionName    *string `json:"-"`
	AliasName       *string `json:"-"`
	FunctionVersion *string `json:"FunctionVersion,omitempty"`
	Description     *string `json:"Description,omitempty"`
}
