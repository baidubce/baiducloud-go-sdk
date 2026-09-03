package cfc

type CreateAliasRequest struct {
	FunctionName    *string `json:"-"`
	FunctionVersion *string `json:"FunctionVersion,omitempty"`
	Name            *string `json:"Name,omitempty"`
	Description     *string `json:"Description,omitempty"`
}
